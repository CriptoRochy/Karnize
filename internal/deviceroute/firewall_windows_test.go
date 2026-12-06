package deviceroute

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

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
	if err := s.AddSublayer(&wf.Sublayer{ID: sl, Name: "Karnize isolated test", Weight: deviceSublayerWeight}); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app, err := applicationID(exe)
	if err != nil {
		t.Fatal(err)
	}
	// The documentation address needs no listening server. A blocked connect
	// returns WSAEACCES; an allowed connect reaches the TCP handshake timeout.
	dst := netip.MustParseAddrPort("192.0.2.1:35972")
	scope := []*wf.Match{match(wf.FieldIPRemoteAddress, dst.Addr()), match(wf.FieldIPRemotePort, dst.Port()), match(wf.FieldIPProtocol, uint8(6))}
	probe := func(wantBlocked bool) {
		t.Helper()
		var last error
		for until := time.Now().Add(4 * time.Second); time.Now().Before(until); {
			c, err := net.DialTimeout("tcp4", dst.String(), 300*time.Millisecond)
			if c != nil {
				c.Close()
			}
			if errors.Is(err, windows.WSAEACCES) == wantBlocked {
				return
			}
			last = err
			time.Sleep(50 * time.Millisecond)
		}
		if events, e := s.DropEvents(); e == nil {
			for i := len(events) - 1; i >= 0; i-- {
				if events[i].RemoteAddr == dst {
					t.Logf("drop app=%q expected=%q filter=%d", events[i].AppID, app, events[i].FilterID)
					break
				}
			}
		}
		t.Fatalf("expected blocked=%v: %v (app=%q)", wantBlocked, last, app)
	}
	add := func(action wf.Action, weight uint64, conditions []*wf.Match) {
		t.Helper()
		id, err := windows.GenerateGUID()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.AddRule(&wf.Rule{ID: wf.RuleID(id), Name: "Karnize outbound test", Layer: wf.LayerALEAuthConnectV4, Sublayer: sl, Conditions: conditions, Action: action, Weight: weight, HardAction: action == wf.ActionBlock}); err != nil {
			t.Fatal(err)
		}
	}
	probe(false)
	add(wf.ActionBlock, 1, scope)
	probe(true)
	add(wf.ActionPermit, 10, append(scope, match(wf.FieldALEAppID, app)))
	probe(false)
}

func TestBasePolicyPreflightLeavesNoFilters(t *testing.T) {
	s, err := wf.New(nil)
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
	layer := wf.SublayerID(id)
	if err := basePolicy(layer, true, false); err != nil {
		t.Fatal(err)
	}
	all, err := s.Sublayers()
	if err != nil {
		t.Fatal(err)
	}
	for _, existing := range all {
		if existing.ID == layer {
			t.Fatal("aborted preflight published its WFP sublayer")
		}
	}
	if err := basePolicy(layer, false, true); err != nil {
		t.Fatalf("idempotent removal after abort: %v", err)
	}
}

func TestBasePolicyRecoveryRemovesCommittedRules(t *testing.T) {
	s, err := wf.New(nil)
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
	layer := wf.SublayerID(id)
	rules := policyFilters(layer)
	// Test the real rule lifetimes and transaction APIs using only addresses
	// reserved for documentation. These filters cannot cut CI connectivity.
	ipv4 := filterCondition{Field: wf.FieldIPRemoteAddress, Value: filterValue{Type: 3, Value: 0xc0000201}}
	ipv6Address := netip.MustParseAddr("2001:db8::1").As16()
	ipv6 := filterCondition{Field: wf.FieldIPRemoteAddress, Value: filterValue{Type: 11, Value: uintptr(unsafe.Pointer(&ipv6Address))}}
	for i := range rules {
		rules[i].ConditionCount = 1
		rules[i].Conditions = &ipv4
		if i%2 == 1 {
			rules[i].Conditions = &ipv6
		}
	}
	t.Cleanup(func() {
		if err := basePolicy(layer, false, true); err != nil {
			t.Error(err)
		}
	})
	err = basePolicyWithRules(layer, rules, true, true)
	runtime.KeepAlive(&ipv6Address)
	if err != nil {
		t.Fatal(err)
	}
	sublayerExists := func() bool {
		t.Helper()
		all, err := s.Sublayers()
		if err != nil {
			t.Fatal(err)
		}
		for _, candidate := range all {
			if candidate.ID == layer {
				return true
			}
		}
		return false
	}
	if !sublayerExists() {
		t.Fatal("transaction didn't install its persistent sublayer")
	}
	if err := basePolicy(layer, false, true); err != nil {
		t.Fatal(err)
	}
	if sublayerExists() {
		t.Fatal("recovery left the sublayer or its filters")
	}
}
