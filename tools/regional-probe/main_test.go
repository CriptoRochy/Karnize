package main

import (
	"context"
	"net"
	"net/netip"
	"testing"
)

func TestControlledNetworkProbe(t *testing.T) {
	challenge := []byte("0123456789abcdef")
	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var endpoint string
			switch protocol {
			case "tcp":
				listener, err := net.Listen("tcp4", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				endpoint = listener.Addr().String()
				go serveTCP(ctx, listener, challenge)
			case "udp":
				listener, err := net.ListenPacket("udp4", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				endpoint = listener.LocalAddr().String()
				go serveUDP(ctx, listener, challenge)
			}
			if code := probe(ctx, protocol, endpoint, challenge, netip.MustParseAddr("127.0.0.1")); code != exitReachable {
				t.Fatalf("controlled echo returned %d", code)
			}
			if code := probe(ctx, protocol, endpoint, challenge, netip.MustParseAddr("127.0.0.2")); code != exitUnexpectedIP {
				t.Fatalf("incorrect source should not pass: %d", code)
			}
		})
	}
}

func TestTCPProbeRefusesMismatchedEcho(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		conn, err := l.Accept()
		if err == nil {
			defer conn.Close()
			conn.Write([]byte("arbitrary connection response\n"))
		}
	}()
	code := probe(context.Background(), "tcp", l.Addr().String(), []byte("0123456789abcdef"), netip.Addr{})
	if code != exitInconclusive {
		t.Fatalf("unrelated response returned %d", code)
	}
}

func TestProbeRejectsUnsafeEndpointInput(t *testing.T) {
	for _, endpoint := range []string{"example.com:443", "0.0.0.0:443", "224.0.0.1:443", "[ff02::1]:443", "127.0.0.1:0"} {
		if code := run([]string{"probe", "-endpoint", endpoint, "-token", "30313233343536373839616263646566"}); code != exitInvalid {
			t.Errorf("%s unexpectedly accepted: %d", endpoint, code)
		}
	}
}
