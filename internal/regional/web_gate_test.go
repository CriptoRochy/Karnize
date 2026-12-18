package regional

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

func TestWebGateRevokesExistingConnectionsAndRecovers(t *testing.T) {
	upstream, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer upstream.Close()
	go func() {
		for {
			conn, err := upstream.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				io.Copy(conn, conn)
			}()
		}
	}()
	expected, err := parseExpectedExit("8.8.8.8")
	if err != nil {
		t.Fatal(err)
	}
	var allow atomic.Bool
	probe := func(context.Context, *url.URL, time.Duration) (netwatch.IPResult, error) {
		if allow.Load() {
			return netwatch.IPResult{IP: expected.String(), Votes: 2}, nil
		}
		return netwatch.IPResult{IP: "1.1.1.1", Votes: 2}, nil
	}
	u := &url.URL{Scheme: "socks5", Host: upstream.Addr().String()}
	if gate, err := startWebGate(context.Background(), u, expected, probe); err == nil {
		gate.close()
		t.Fatal("started with a different exit IP")
	}
	allow.Store(true)
	g, err := startWebGate(context.Background(), u, expected, probe)
	if err != nil {
		t.Fatal(err)
	}
	defer g.close()
	open := func(t *testing.T) net.Conn {
		t.Helper()
		conn, err := net.DialTimeout("tcp", g.listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		conn.SetDeadline(time.Now().Add(time.Second))
		return conn
	}
	exchange := func(conn net.Conn) error {
		if _, err := conn.Write([]byte("test")); err != nil {
			return err
		}
		var payload [4]byte
		_, err := io.ReadFull(conn, payload[:])
		if err == nil && string(payload[:]) != "test" {
			return fmt.Errorf("unexpected payload: %q", payload)
		}
		return err
	}
	first := open(t)
	if err := exchange(first); err != nil {
		t.Fatal(err)
	}
	allow.Store(false)
	if g.check() {
		t.Fatal("accepted a different exit IP")
	}
	assertBlocked := func(conn net.Conn) {
		t.Helper()
		if err := exchange(conn); err == nil {
			t.Fatal("connection passed while blocked")
		} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
			t.Fatal("connection remained open while blocked")
		}
	}
	assertBlocked(first)
	assertBlocked(open(t))
	allow.Store(true)
	if !g.check() {
		t.Fatal("did not recover after the expected IP returned")
	}
	if err := exchange(open(t)); err != nil {
		t.Fatal(err)
	}
	assertBlocked(first)
}
