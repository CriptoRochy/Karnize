package deviceroute

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"testing"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
)

// Exercise WFP on a Windows runner without changing routing for any other
// process. All test filters apply to this test executable and one documentation-only destination.
func TestWFPOutboundPolicy(t *testing.T) {
	s, err := wf.New(&wf.Options{Name: "Karnize routing test", Dynamic: true})
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Skip("administrator access required for WFP")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, err := windows.GenerateGUID()
	if err != nil {
		t.Fatal(err)
	}
	sl := wf.SublayerID(id)
	if err := s.AddSublayer(&wf.Sublayer{ID: sl, Name: "Karnize isolated test", Weight: 0x8000}); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app, err := wf.AppID(exe)
	if err != nil {
		t.Fatal(err)
	}
	// An off-host destination exercises the same classification path as real
	// Internet traffic. UDP needs no reachable server or external response.
	dst := netip.MustParseAddrPort("192.0.2.1:35972")
	scope := []*wf.Match{match(wf.FieldALEAppID, app), match(wf.FieldIPRemoteAddress, dst.Addr()), match(wf.FieldIPRemotePort, dst.Port()), match(wf.FieldIPProtocol, uint8(17))}
	send := func(wantBlocked bool) {
		t.Helper()
		c, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(dst))
		if err == nil {
			_, err = c.Write([]byte{0})
			c.Close()
		}
		if wantBlocked && !errors.Is(err, windows.WSAEACCES) || !wantBlocked && err != nil {
			t.Fatalf("expected blocked=%v: %v", wantBlocked, err)
		}
	}
	add := func(action wf.Action, weight uint64, conditions []*wf.Match) {
		t.Helper()
		id, err := windows.GenerateGUID()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.AddRule(&wf.Rule{ID: wf.RuleID(id), Name: "Karnize outbound test", Layer: wf.LayerALEAuthConnectV4, Sublayer: sl, Conditions: conditions, Action: action, Weight: weight}); err != nil {
			t.Fatal(err)
		}
	}
	send(false)
	add(wf.ActionBlock, 1, scope)
	send(true)
	add(wf.ActionPermit, 10, scope)
	send(false)
}
