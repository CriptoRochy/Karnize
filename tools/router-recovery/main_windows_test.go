package main

import (
	"errors"
	"net/netip"
	"syscall"
	"testing"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
)

func TestRemoveRulesIsScopedAndIdempotent(t *testing.T) {
	session, err := wf.New(&wf.Options{Name: "Karnize recovery test", Dynamic: true})
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Skip("requires administrator access to WFP")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	create := func() (wf.SublayerID, wf.RuleID) {
		t.Helper()
		guid, err := windows.GenerateGUID()
		if err != nil {
			t.Fatal(err)
		}
		layer := wf.SublayerID(guid)
		if err := session.AddSublayer(&wf.Sublayer{ID: layer, Name: "Scoped Karnize recovery test"}); err != nil {
			t.Fatal(err)
		}
		id := wf.RuleID(layer)
		id.Data1++
		rule := wf.Rule{ID: id, Name: "Scoped Karnize recovery test", Layer: wf.LayerALEAuthConnectV4, Sublayer: layer, Action: wf.ActionPermit, Conditions: []*wf.Match{
			{Field: wf.FieldIPRemoteAddress, Op: wf.MatchTypeEqual, Value: netip.MustParseAddr("192.0.2.1")},
			{Field: wf.FieldIPRemotePort, Op: wf.MatchTypeEqual, Value: uint16(35972)},
		}}
		if err := session.AddRule(&rule); err != nil {
			t.Fatal(err)
		}
		return layer, id
	}
	target, targetRule := create()
	_, unrelatedRule := create()
	for range 2 {
		if err := removeRules(session, target); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.DeleteRule(targetRule); !errors.Is(err, syscall.Errno(windows.FWP_E_FILTER_NOT_FOUND)) {
		t.Fatalf("expected target filter removed: %v", err)
	}
	if err := session.DeleteRule(unrelatedRule); err != nil {
		t.Fatalf("unrelated filter was changed: %v", err)
	}
}
