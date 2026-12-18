package regional

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestBlockedDestinationsNormalizeAndRejectInvalidInput(t *testing.T) {
	rules, err := parseBlockedDestinations("8.8.4.4, 2001:4860:4860::/48\n::ffff:1.1.1.0/120")
	if err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"8.8.4.4", "2001:4860:4860::8888", "1.1.1.1", "::ffff:1.1.1.1", "127.0.0.1", "fd00::1", "8.8.4.4"} {
		if rules.permits(netip.MustParseAddr(ip)) {
			t.Errorf("permitted %s", ip)
		}
	}
	if !rules.permits(netip.MustParseAddr("9.9.9.9")) {
		t.Fatal("blocked an unrelated destination")
	}
	for _, raw := range []string{"example.com", "10.0.0.0/40", "::ffff:1.1.0.0/80", strings.Repeat("8.8.8.8 ", 65)} {
		if _, err := parseBlockedDestinations(raw); err == nil {
			t.Errorf("accepted invalid rule %q", raw)
		}
	}
}

func TestSOCKSPolicyPinsDNSResultsAndRejectsBlockedDestinations(t *testing.T) {
	for _, tt := range []struct {
		name     string
		request  string
		resolved []string
		reply    byte
		wantDial string
	}{
		{name: "blocked IP", request: "8.8.8.8", reply: 2},
		{name: "mixed DNS answer", request: "example.test", resolved: []string{"9.9.9.9", "8.8.8.8"}, reply: 2},
		{name: "proxied DNS", request: "example.test", resolved: []string{"9.9.9.9"}, wantDial: "9.9.9.9:443"},
		{name: "DNS failure", request: "example.test", reply: 4},
		{name: "private literal", request: "10.10.1.2", reply: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, client := net.Pipe()
			defer client.Close()
			defer server.Close()
			client.SetDeadline(time.Now().Add(time.Second))
			rules, _ := parseBlockedDestinations("8.8.8.0/24")
			var called string
			dial := func(_ context.Context, network, addr string) (net.Conn, error) {
				if network != "tcp" {
					return nil, errors.New("unexpected transport")
				}
				called = addr
				a, b := net.Pipe()
				b.Close()
				return a, nil
			}
			resolve := func(_ context.Context, host string) ([]netip.Addr, error) {
				if host != tt.request {
					return nil, errors.New("wrong hostname")
				}
				var addresses []netip.Addr
				for _, value := range tt.resolved {
					addresses = append(addresses, netip.MustParseAddr(value))
				}
				return addresses, nil
			}
			done := make(chan error, 1)
			go func() {
				conn, ready, err := socksPolicyConnection(rules, dial, resolve)(context.Background(), server)
				if err == nil {
					defer conn.Close()
					err = ready()
				}
				done <- err
			}()
			if _, err := client.Write([]byte{5, 1, 0}); err != nil {
				t.Fatal(err)
			}
			var auth [2]byte
			if _, err := io.ReadFull(client, auth[:]); err != nil || auth != [2]byte{5, 0} {
				t.Fatalf("handshake %v, %v", auth, err)
			}
			message := []byte{5, 1, 0, 3}
			if ip, err := netip.ParseAddr(tt.request); err == nil {
				message[3] = 1
				message = append(message, ip.AsSlice()...)
			} else {
				message = append(message, byte(len(tt.request)))
				message = append(message, tt.request...)
			}
			message = binary.BigEndian.AppendUint16(message, 443)
			if _, err := client.Write(message); err != nil {
				t.Fatal(err)
			}
			var reply [10]byte
			if _, err := io.ReadFull(client, reply[:]); err != nil || reply[1] != tt.reply {
				t.Fatalf("reply %v, %v", reply, err)
			}
			if err := <-done; (err != nil) != (tt.reply != 0) {
				t.Fatalf("connection error: %v", err)
			}
			if called != tt.wantDial {
				t.Fatalf("dialed %q, want %q", called, tt.wantDial)
			}
		})
	}
}
