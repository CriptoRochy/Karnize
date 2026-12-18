package regional

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"sync/atomic"

	"github.com/CriptoRochy/Karnize/internal/netwatch"
	"golang.org/x/net/proxy"
	"io"
	"net"
	"reflect"
	"testing"
	"time"
)

func TestHappSandboxPolicyAllowsOnlyItsLoopbackProxy(t *testing.T) {
	rules := happSandboxSettings(12345, socksCredentials{login: "karnize", password: "example"})
	var access, proxy []string
	for _, rule := range rules {
		switch rule.key {
		case "NetworkAccess":
			access = append(access, rule.value)
		case "NetworkUseProxy":
			proxy = append(proxy, rule.value)
		}
	}
	if !reflect.DeepEqual(access, []string{"*,Block", "*,Allow;Port=12345;Address=127.0.0.1;Protocol=TCP"}) {
		t.Fatalf("unexpected access rules: %v", access)
	}
	if !reflect.DeepEqual(proxy, []string{"*,Address=127.0.0.1;Port=12345;Auth=Yes;Login=karnize;Password=example"}) {
		t.Fatalf("unexpected proxy rules: %v", proxy)
	}
}

func TestHappRelayRequiresMatchingCredentials(t *testing.T) {
	for _, tt := range []struct {
		name, password string
		method, want   byte
	}{
		{name: "unauthenticated", method: 0, want: 255},
		{name: "wrong password", password: "wrong", method: 2, want: 1},
		{name: "accepted", password: "sample", method: 2, want: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, client := net.Pipe()
			defer client.Close()
			defer server.Close()
			client.SetDeadline(time.Now().Add(time.Second))
			server.SetDeadline(time.Now().Add(time.Second))
			result := make(chan error, 1)
			go func() {
				_, _, err := readSOCKSRequest(server, &socksCredentials{"karnize", "sample"})
				result <- err
			}()
			if _, err := client.Write([]byte{5, 1, tt.method}); err != nil {
				t.Fatal(err)
			}
			var status [2]byte
			if _, err := io.ReadFull(client, status[:]); err != nil {
				t.Fatal(err)
			}
			if tt.method == 0 {
				if status != [2]byte{5, 255} || <-result == nil {
					t.Fatalf("unauthenticated method was accepted: %v", status)
				}
				return
			}
			if status != [2]byte{5, 2} {
				t.Fatalf("wrong method: %v", status)
			}
			auth := append([]byte{1, 7}, []byte("karnize")...)
			auth = append(auth, byte(len(tt.password)))
			auth = append(auth, []byte(tt.password)...)
			if _, err := client.Write(auth); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadFull(client, status[:]); err != nil || status != [2]byte{1, tt.want} {
				t.Fatalf("credential status: %v, %v", status, err)
			}
			if tt.want == 0 {
				if _, err := client.Write([]byte{5, 1, 0, 1, 8, 8, 8, 8, 1, 187}); err != nil {
					t.Fatal(err)
				}
			}
			if err := <-result; (err != nil) != (tt.want != 0) {
				t.Fatalf("authentication result: %v", err)
			}
		})
	}
}

func TestAuthenticatedHappRelayDisconnectAndRecovery(t *testing.T) {
	expected, _ := parseExpectedExit("8.8.8.8")
	rules, _ := parseBlockedDestinations("1.1.1.0/24")
	auth := socksCredentials{"karnize", "test-session"}
	var healthy atomic.Bool
	healthy.Store(true)
	dial := func(context.Context, string, string) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			io.Copy(server, server)
		}()
		return client, nil
	}
	connect := socksPolicyConnectionWithAuth(rules, dial, nil, &auth)
	gate, err := startProxyGate(context.Background(), &url.URL{Scheme: "socks5", Host: "127.0.0.1:10808"}, expected,
		func(context.Context, *url.URL, time.Duration) (netwatch.IPResult, error) {
			if healthy.Load() {
				return netwatch.IPResult{IP: "8.8.8.8", Votes: 2}, nil
			}
			return netwatch.IPResult{IP: "9.9.9.9", Votes: 2}, nil
		}, connect)
	if err != nil {
		t.Fatal(err)
	}
	defer gate.close()
	client, err := proxy.SOCKS5("tcp", gate.listener.Addr().String(), &proxy.Auth{User: auth.login, Password: auth.password}, &net.Dialer{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	open := func(dest string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		return client.(proxy.ContextDialer).DialContext(ctx, "tcp", dest)
	}
	exchange := func(conn net.Conn) {
		t.Helper()
		conn.SetDeadline(time.Now().Add(time.Second))
		if _, err := conn.Write([]byte("ok")); err != nil {
			t.Fatal(err)
		}
		var response [2]byte
		if _, err := io.ReadFull(conn, response[:]); err != nil || string(response[:]) != "ok" {
			t.Fatalf("proxy echo: %q, %v", response, err)
		}
	}
	conn, err := open("8.8.4.4:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	exchange(conn)
	if denied, err := open("1.1.1.1:443"); err == nil {
		denied.Close()
		t.Fatal("forbidden destination connected")
	}
	healthy.Store(false)
	if gate.check() {
		t.Fatal("different exit IP was allowed")
	}
	conn.SetReadDeadline(time.Now().Add(time.Second))
	var data [1]byte
	if _, err := conn.Read(data[:]); err == nil {
		t.Fatal("the old connection survived revocation")
	} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatal("the old connection did not close")
	}
	if denied, err := open("8.8.4.4:443"); err == nil {
		denied.Close()
		t.Fatal("new connection opened while blocked")
	}
	healthy.Store(true)
	if !gate.check() {
		t.Fatal("did not recover after the allowed exit returned")
	}
	recovered, err := open("8.8.4.4:443")
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	exchange(recovered)
}

func TestManualPauseIsScopedAndStaleChecksCannotResume(t *testing.T) {
	expected, _ := parseExpectedExit("8.8.8.8")
	lifetime, cancel := context.WithCancel(context.Background())
	defer cancel()
	var waitOnProbe atomic.Bool
	var healthy atomic.Bool
	healthy.Store(true)
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	probe := func(ctx context.Context, _ *url.URL, _ time.Duration) (netwatch.IPResult, error) {
		if waitOnProbe.Load() {
			started <- struct{}{}
			select {
			case <-release:
			case <-ctx.Done():
				return netwatch.IPResult{}, ctx.Err()
			}
		}
		if healthy.Load() {
			return netwatch.IPResult{IP: "8.8.8.8", Votes: 2}, nil
		}
		return netwatch.IPResult{IP: "9.9.9.9", Votes: 2}, nil
	}
	endpoint := &url.URL{Scheme: "socks5", Host: "127.0.0.1:10808"}
	first, err := startProxyGate(lifetime, endpoint, expected, probe, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := startProxyGate(lifetime, endpoint, expected, probe, nil)
	if err != nil {
		t.Fatal(err)
	}
	var sessions HappSandboxes
	sessions.register("One", &happSessionEntry{session: HappSession{Box: "One", App: "demo.exe", ExpectedIP: expected.String()}, gate: first})
	sessions.register("Two", &happSessionEntry{session: HappSession{Box: "Two", App: "other.exe", ExpectedIP: expected.String()}, gate: second})
	waitOnProbe.Store(true)
	finished := make(chan bool, 1)
	go func() { finished <- first.check() }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}
	state, err := sessions.SetPaused("one", true)
	if err != nil || state != "paused" {
		t.Fatalf("pause: %s %v", state, err)
	}
	waitOnProbe.Store(false)
	close(release)
	if <-finished || first.check() {
		t.Fatal("a probe reopened a manually paused relay")
	}
	items := sessions.Sessions()
	if len(items) != 2 || items[0].Status != "paused" || items[1].Status != "allowed" {
		t.Fatalf("unexpected session states: %+v", items)
	}

	healthy.Store(false)
	state, err = sessions.SetPaused("One", false)
	if err != nil || state != "blocked" {
		t.Fatalf("resume on the wrong IP: %s %v", state, err)
	}
	healthy.Store(true)
	state, err = sessions.SetPaused("One", false)
	if err != nil || state != "allowed" {
		t.Fatalf("resume on verified IP: %s %v", state, err)
	}
	if _, err := sessions.SetPaused("UnmanagedBox", true); err == nil {
		t.Fatal("accepted a box not managed by Karnize")
	}
}

func TestHappLifecycleRestartAndStop(t *testing.T) {
	expected, _ := parseExpectedExit("8.8.8.8")
	lifetime, cancel := context.WithCancel(context.Background())
	defer cancel()
	var healthy atomic.Bool
	healthy.Store(true)
	probe := func(context.Context, *url.URL, time.Duration) (netwatch.IPResult, error) {
		if healthy.Load() {
			return netwatch.IPResult{IP: "8.8.8.8", Votes: 2}, nil
		}
		return netwatch.IPResult{IP: "9.9.9.9", Votes: 2}, nil
	}
	gate, err := startProxyGate(lifetime, &url.URL{Scheme: "socks5", Host: "127.0.0.1:10808"}, expected, probe, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gate.close()
	var sessions HappSandboxes
	var calls []string
	var stopErr error
	var loseRouteDuringStop bool
	entry := &happSessionEntry{
		session: HappSession{Box: "KarnizeH_123", App: "Demo.exe", PID: 123},
		gate:    gate,
		verify:  func() error { calls = append(calls, "verify"); return nil },
		stop: func(context.Context) error {
			calls = append(calls, "stop")
			if status, _ := gate.status(); status != "paused" {
				t.Fatalf("stop called before network was paused: %s", status)
			}
			if loseRouteDuringStop {
				healthy.Store(false)
			}
			return stopErr
		},
		launch: func(context.Context) (NativeResult, error) {
			calls = append(calls, "launch")
			return NativeResult{Box: "KarnizeH_123", PID: 456, Status: "confirmed"}, nil
		},
	}
	sessions.register(entry.session.Box, entry)
	healthy.Store(false)
	if _, err := sessions.Control(lifetime, entry.session.Box, true); !errors.Is(err, ErrHappExitUnconfirmed) {
		t.Fatalf("unsafe restart result: %v", err)
	}
	if !slices.Equal(calls, []string{"verify"}) {
		t.Fatalf("called termination when the route was unavailable: %v", calls)
	}
	calls = nil
	healthy.Store(true)
	loseRouteDuringStop = true
	if _, err := sessions.Control(lifetime, entry.session.Box, true); !errors.Is(err, ErrHappExitUnconfirmed) {
		t.Fatalf("restarted after route changed during stop: %v", err)
	}
	if !slices.Equal(calls, []string{"verify", "stop"}) || sessions.NetworkStatus(entry.session.Box) != "paused" {
		t.Fatalf("failed restart did not leave the relay paused: %v", calls)
	}
	loseRouteDuringStop = false
	calls = nil
	healthy.Store(true)
	gate.setPaused(true)
	result, err := sessions.Control(lifetime, entry.session.Box, true)
	if err != nil || result.PID != 456 || sessions.Sessions()[0].PID != 456 ||
		sessions.NetworkStatus(entry.session.Box) != "paused" || !slices.Equal(calls, []string{"verify", "stop", "launch"}) {
		t.Fatalf("restart result = %+v, %v; status = %s; calls = %v", result, err, sessions.NetworkStatus(entry.session.Box), calls)
	}
	stopErr = ErrHappStopUnconfirmed
	if _, err := sessions.Control(lifetime, entry.session.Box, false); !errors.Is(err, stopErr) || gate.ctx.Err() != nil {
		t.Fatalf("failed stop reported success: %v", err)
	}
	stopErr = nil
	result, err = sessions.Control(lifetime, entry.session.Box, false)
	if err != nil || result.Status != "stopped" || len(sessions.Sessions()) != 0 {
		t.Fatalf("stop result = %+v, %v", result, err)
	}
	if _, err = sessions.Control(lifetime, entry.session.Box, true); !errors.Is(err, ErrHappSessionMissing) {
		t.Fatalf("stopped sandbox could be restarted: %v", err)
	}
}
