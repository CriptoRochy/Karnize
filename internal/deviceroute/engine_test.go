package deviceroute

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Exercise the actual engine without modifying the host network. SOCKS supplies
// the destination address that the production TUN inbound receives.
func TestEngineVPNDisconnect(t *testing.T) {
	binary := os.Getenv("KARNIZE_TEST_SING_BOX")
	if binary == "" {
		t.Skip("set KARNIZE_TEST_SING_BOX to run the engine")
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") }))
	defer backend.Close()
	_, port, err := net.SplitHostPort(backend.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	freePort := func() int {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return l.Addr().(*net.TCPAddr).Port
	}
	vpnPort, clientPort := freePort(), freePort()
	inbound := func(p int) []fields { return []fields{{"type": "socks", "listen": "127.0.0.1", "listen_port": p}} }
	hosts := func(tag string) fields {
		return fields{"type": "hosts", "tag": tag, "predefined": fields{"sample.ru": "127.0.0.1", "sample.ru.example": "127.0.0.1"}}
	}
	start := func(config fields, port int) func() {
		t.Helper()
		dir := t.TempDir()
		data, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		log, err := os.Create(filepath.Join(dir, "engine.log"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { log.Close() })
		cmd := exec.Command(binary, "run", "-c", "stdin")
		cmd.Dir = dir
		cmd.Stdin = bytes.NewReader(data)
		cmd.Stderr = log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		stopped := false
		stop := func() {
			if !stopped {
				cmd.Process.Kill()
				cmd.Wait()
				stopped = true
			}
		}
		t.Cleanup(stop)
		for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
			conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 50*time.Millisecond)
			if err == nil {
				conn.Close()
				return stop
			}
			time.Sleep(20 * time.Millisecond)
		}
		out, _ := os.ReadFile(log.Name())
		t.Fatalf("engine startup: %s", out)
		return nil
	}
	vpn := fields{"inbounds": inbound(vpnPort), "dns": fields{"servers": []fields{hosts("upstream")}}, "outbounds": []fields{{"type": "direct", "domain_resolver": "upstream"}}}
	stopVPN := start(vpn, vpnPort)
	data, err := profile(Settings{Physical: "lo", SOCKS: fmt.Sprintf("127.0.0.1:%d", vpnPort), Endpoint: "203.0.113.1", Core: "/example/v2ray"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	var config fields
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	dnsPort := freePort()
	config["inbounds"] = append(inbound(clientPort), fields{"type": "direct", "listen": "127.0.0.1", "listen_port": dnsPort, "override_port": 53, "override_address": "1.1.1.1"})
	// Resolve the direct destination locally while exercising the production DNS rules.
	servers := config["dns"].(map[string]any)["servers"].([]any)
	servers[1] = hosts("ru-dns")
	start(config, clientPort)
	proxy, _ := url.Parse(fmt.Sprintf("socks5://127.0.0.1:%d", clientPort))
	client := http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true}, Timeout: 2 * time.Second}
	probe := func(host string, want bool) {
		t.Helper()
		resp, err := client.Get("http://" + net.JoinHostPort(host, port))
		ok := false
		if err == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			ok = string(b) == "ok"
		}
		if ok != want {
			t.Fatalf("%s: got success=%v want %v (%v)", host, ok, want, err)
		}
	}
	resolver := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, fmt.Sprintf("127.0.0.1:%d", dnsPort))
	}}
	lookup := func(name string) []netip.Addr {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		ips, err := resolver.LookupNetIP(ctx, "ip", name+".")
		if err != nil || len(ips) != 2 {
			t.Fatalf("expected synthetic A and AAAA for %s: %v %v", name, ips, err)
		}
		for _, ip := range ips {
			if !netip.MustParsePrefix("198.18.0.0/15").Contains(ip.Unmap()) && !netip.MustParsePrefix("fc00::/18").Contains(ip) {
				t.Fatalf("expected synthetic IP, got %v", ip)
			}
		}
		return ips
	}
	ru, other := lookup("sample.ru"), lookup("sample.ru.example")
	for _, ips := range [][]netip.Addr{ru, other} {
		for _, ip := range ips {
			probe(ip.String(), true)
		}
	}
	stopVPN()
	for _, ip := range ru {
		probe(ip.String(), true)
	}
	for _, ip := range other {
		probe(ip.String(), false)
	}
	probe("sample.ru", true)
	probe("sample.ru.example", false)
	probe("127.0.0.1", false)
	start(vpn, vpnPort)
	probe("sample.ru.example", true)
}
