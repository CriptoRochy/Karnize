package deviceroute

import (
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
)

// Exercise WFP on a Windows runner without changing routing for any other
// process. All test filters apply to this test executable and one loopback port.
func TestWFPLoopbackPolicy(t *testing.T) {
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
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app, err := wf.AppID(exe)
	if err != nil {
		t.Fatal(err)
	}
	dst := listener.Addr().(*net.TCPAddr)
	scope := []*wf.Match{match(wf.FieldALEAppID, app), match(wf.FieldIPRemotePort, uint16(dst.Port)), match(wf.FieldIPProtocol, uint8(6))}
	dial := func(want bool) {
		t.Helper()
		c, err := net.DialTimeout("tcp4", dst.String(), time.Second)
		if err == nil {
			c.Close()
		}
		if (err == nil) != want {
			t.Fatalf("dial expected %v, got %v", want, err)
		}
	}
	add := func(action wf.Action, weight uint64, conditions []*wf.Match) {
		t.Helper()
		id, err := windows.GenerateGUID()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.AddRule(&wf.Rule{ID: wf.RuleID(id), Name: "Karnize loopback test", Layer: wf.LayerALEAuthConnectV4, Sublayer: sl, Conditions: conditions, Action: action, Weight: weight}); err != nil {
			t.Fatal(err)
		}
	}
	dial(true)
	add(wf.ActionBlock, 1, scope)
	dial(false)
	add(wf.ActionPermit, 10, append(scope, &wf.Match{Field: wf.FieldFlags, Op: wf.MatchTypeFlagsAllSet, Value: wf.ConditionFlagIsLoopback}))
	dial(true)
}
