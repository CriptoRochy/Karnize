package regional

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

const webProbeTimeout = 3 * time.Second

type webProbe func(context.Context, *url.URL, time.Duration) (netwatch.IPResult, error)

// webGate relays TCP exclusively to the configured proxy. A change in the
// observed exit closes both sides of existing connections without exiting Edge.
type webGate struct {
	listener net.Listener
	ctx      context.Context
	cancel   context.CancelFunc
	upstream *url.URL
	expected netip.Addr
	probe    webProbe
	connect  proxyConnection

	mu      sync.Mutex
	allowed bool
	clients map[net.Conn]*gateClient
}

type gateClient struct {
	ctx      context.Context
	cancel   context.CancelFunc
	upstream net.Conn
}

func parseExpectedExit(raw string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(raw))
	ip = ip.Unmap()
	if err != nil || ip.Zone() != "" || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return netip.Addr{}, errors.New("enter an allowed public IPv4 or IPv6 address")
	}
	return ip, nil
}

func startWebGate(parent context.Context, upstream *url.URL, expected netip.Addr, probe webProbe) (*webGate, error) {
	return startProxyGate(parent, upstream, expected, probe, nil)
}

func startProxyGate(parent context.Context, upstream *url.URL, expected netip.Addr, probe webProbe, connect proxyConnection) (*webGate, error) {
	ctx, cancel := context.WithCancel(parent)
	g := &webGate{
		ctx: ctx, cancel: cancel, upstream: upstream, expected: expected,
		probe: probe, connect: connect, clients: make(map[net.Conn]*gateClient),
	}
	if !g.check() {
		cancel()
		return nil, errors.New("the configured proxy did not confirm the allowed exit IP")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		cancel()
		return nil, err
	}
	g.listener = listener
	go g.accept()
	go g.watch()
	return g, nil
}

func (g *webGate) endpoint() string {
	return g.upstream.Scheme + "://" + g.listener.Addr().String()
}

func (g *webGate) close() {
	g.cancel()
	g.listener.Close()
	g.setAllowed(false)
}

func (g *webGate) check() bool {
	ctx, cancel := context.WithTimeout(g.ctx, webProbeTimeout)
	defer cancel()
	result, err := g.probe(ctx, g.upstream, webProbeTimeout)
	ip, parseErr := netip.ParseAddr(result.IP)
	allowed := err == nil && ctx.Err() == nil && result.Confirmed(2) &&
		parseErr == nil && ip.Unmap() == g.expected
	g.setAllowed(allowed)
	return allowed
}

func (g *webGate) setAllowed(allowed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.allowed = allowed && g.ctx.Err() == nil
	if g.allowed {
		return
	}
	for client, session := range g.clients {
		session.cancel()
		client.Close()
		if session.upstream != nil {
			session.upstream.Close()
		}
		delete(g.clients, client)
	}
}

func (g *webGate) watch() {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	defer g.close()
	for {
		select {
		case <-g.ctx.Done():
			return
		case <-tick.C:
			g.check()
		}
	}
}

func (g *webGate) accept() {
	for {
		client, err := g.listener.Accept()
		if err != nil {
			g.close()
			return
		}
		g.mu.Lock()
		allowed := g.allowed && g.ctx.Err() == nil && len(g.clients) < 128
		var session *gateClient
		if allowed {
			ctx, cancel := context.WithCancel(g.ctx)
			session = &gateClient{ctx: ctx, cancel: cancel}
			g.clients[client] = session
		}
		g.mu.Unlock()
		if allowed {
			go g.relay(client, session)
		} else {
			client.Close()
		}
	}
}

func (g *webGate) relay(client net.Conn, session *gateClient) {
	defer client.Close()
	defer session.cancel()
	defer func() {
		g.mu.Lock()
		delete(g.clients, client)
		g.mu.Unlock()
	}()
	var upstream net.Conn
	var ready func() error
	var err error
	if g.connect != nil {
		upstream, ready, err = g.connect(session.ctx, client)
	} else {
		upstream, err = (&net.Dialer{Timeout: webProbeTimeout}).DialContext(session.ctx, "tcp", g.upstream.Host)
	}
	if err != nil {
		return
	}
	defer upstream.Close()
	g.mu.Lock()
	_, stillAllowed := g.clients[client]
	if stillAllowed {
		session.upstream = upstream
	}
	g.mu.Unlock()
	if !stillAllowed || (ready != nil && ready() != nil) {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := io.Copy(upstream, client); err != nil {
			upstream.Close()
		} else if half, ok := upstream.(interface{ CloseWrite() error }); ok {
			half.CloseWrite()
		} else {
			upstream.Close()
		}
	}()
	io.Copy(client, upstream)
	client.Close()
	<-done
}
