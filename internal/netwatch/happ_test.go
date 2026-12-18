package netwatch

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func TestHappFamilyAgreement(t *testing.T) {
	for _, test := range []struct {
		name, first, second string
		ipv6                bool
		want                error
	}{
		{"ipv4", "8.8.8.8", "8.8.8.8", false, nil},
		{"ipv6", "2606:4700::1111", "2606:4700:0:0::1111", true, nil},
		{"different", "8.8.8.8", "1.1.1.1", false, ErrHappMismatch},
		{"mixed", "8.8.8.8", "2606:4700::1111", false, ErrHappFamily},
		{"missing", "8.8.8.8", "", false, ErrHappSources},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/first" {
					io.WriteString(w, test.first)
					return
				}
				io.WriteString(w, test.second)
			}))
			defer server.Close()
			client := server.Client()
			client.Timeout = time.Second
			result, err := happFamilyIP(context.Background(), client, []string{server.URL + "/first", server.URL + "/second"}, test.ipv6)
			if !errors.Is(err, test.want) || result.Confirmed(2) != (test.want == nil) {
				t.Fatalf("result = %+v, error = %v; want %v", result, err, test.want)
			}
		})
	}
}

func TestHappProbeUsesExplicitHTTPProxy(t *testing.T) {
	var directCalls, connectCalls atomic.Int32
	var reject atomic.Bool
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		directCalls.Add(1)
		_, _ = io.WriteString(w, "8.8.4.4")
	}))
	defer target.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != target.Listener.Addr().String() {
			t.Errorf("unexpected proxy request: %s %s", r.Method, r.Host)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		connectCalls.Add(1)
		if reject.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		upstream, err := net.DialTimeout("tcp", r.Host, time.Second)
		if err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer upstream.Close()
		conn, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_, _ = buf.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err = buf.Flush(); err != nil {
			t.Error(err)
			return
		}
		done := make(chan struct{})
		go func() {
			_, _ = io.Copy(upstream, buf)
			_ = upstream.Close()
			close(done)
		}()
		_, _ = io.Copy(conn, upstream)
		_ = conn.Close()
		<-done
	}))
	defer proxy.Close()

	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := happClient(proxyURL, 2*time.Second)
	client.Transport.(*http.Transport).TLSClientConfig = target.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	t.Setenv("NO_PROXY", "*")
	probe := func() (IPResult, error) {
		return happIP(context.Background(), client, []string{target.URL})
	}
	if result, err := probe(); err != nil || result.IP != "8.8.4.4" {
		t.Fatalf("reachable proxy: %+v, %v", result, err)
	}
	reject.Store(true)
	if result, err := probe(); !errors.Is(err, ErrOffline) || result.IP != "" {
		t.Fatalf("refusing proxy: %+v, %v", result, err)
	}
	if connectCalls.Load() != 2 || directCalls.Load() != 1 {
		t.Fatalf("requests: %d CONNECT, %d endpoint", connectCalls.Load(), directCalls.Load())
	}
}

func TestHappSOCKSProbeSendsDomainToProxy(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	destination := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		var greeting [3]byte
		if _, err := io.ReadFull(conn, greeting[:]); err != nil || greeting != [3]byte{5, 1, 0} {
			return
		}
		if _, err := conn.Write([]byte{5, 0}); err != nil {
			return
		}
		var header [5]byte
		if _, err := io.ReadFull(conn, header[:]); err != nil || header[0] != 5 || header[1] != 1 || header[3] != 3 {
			return
		}
		tail := make([]byte, int(header[4])+2)
		if _, err := io.ReadFull(conn, tail); err != nil {
			return
		}
		destination <- string(tail[:len(tail)-2])
		_, _ = conn.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
	}()
	client := happClient(&url.URL{Scheme: "socks5", Host: listener.Addr().String()}, 2*time.Second)
	_, err = happIP(context.Background(), client, []string{"https://ip-probe.invalid/"})
	if !errors.Is(err, ErrOffline) {
		t.Fatalf("refusing SOCKS proxy: %v", err)
	}
	select {
	case got := <-destination:
		if got != "ip-probe.invalid" {
			t.Fatalf("unexpected SOCKS domain: %s", got)
		}
	default:
		t.Fatal("proxy did not receive the destination domain")
	}
}
