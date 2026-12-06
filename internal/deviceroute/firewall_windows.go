package deviceroute

import (
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
)

// Fixed IDs allow offline recovery without touching another firewall's rules.
const deviceSublayerWeight = 0xffff

var sublayer = wf.SublayerID{Data1: 0x5ca7a226, Data2: 0xe524, Data3: 0x434d, Data4: [8]byte{0xa4, 0x33, 0x72, 0x87, 0x86, 0xc3, 0x96, 0x91}}
var layers = []wf.LayerID{wf.LayerALEAuthConnectV4, wf.LayerALEAuthConnectV6, wf.LayerALEAuthRecvAcceptV4, wf.LayerALEAuthRecvAcceptV6}

func denyID(index int) wf.RuleID {
	id := wf.RuleID(sublayer)
	id.Data1 += uint32(index + 1)
	return id
}

func ensure(err error) error {
	if errors.Is(err, syscall.Errno(windows.FWP_E_ALREADY_EXISTS)) {
		return nil
	}
	return err
}
func lockNetwork() error {
	session, err := wf.New(nil)
	if err != nil {
		return err
	}
	defer session.Close()
	if err = ensure(session.AddSublayer(&wf.Sublayer{ID: sublayer, Name: "Karnize device routing", Persistent: true, Weight: deviceSublayerWeight})); err != nil {
		return err
	}
	for i, layer := range layers {
		err = ensure(session.AddRule(&wf.Rule{ID: denyID(i), Name: "Karnize: require routed connection", Layer: layer, Sublayer: sublayer, Weight: 1, Action: wf.ActionBlock, HardAction: true, Persistent: true}))
		if err != nil {
			return err
		}
	}
	return nil
}

func unlock() error {
	session, err := wf.New(nil)
	if err != nil {
		return err
	}
	defer session.Close()
	for i := range layers {
		err = session.DeleteRule(denyID(i))
		if err != nil && !errors.Is(err, syscall.Errno(windows.FWP_E_FILTER_NOT_FOUND)) {
			return err
		}
	}
	err = session.DeleteSublayer(sublayer)
	if errors.Is(err, syscall.Errno(windows.FWP_E_SUBLAYER_NOT_FOUND)) {
		return nil
	}
	return err
}
func match(f wf.FieldID, v any) *wf.Match {
	return &wf.Match{Field: f, Op: wf.MatchTypeEqual, Value: v}
}
func permit(s *wf.Session, layer wf.LayerID, name string, conditions ...*wf.Match) error {
	id, err := windows.GenerateGUID()
	if err != nil {
		return err
	}
	return s.AddRule(&wf.Rule{ID: wf.RuleID(id), Name: "Karnize: " + name, Layer: layer, Sublayer: sublayer, Weight: 10, Conditions: conditions, Action: wf.ActionPermit})
}
func permitCarrier(s *wf.Session, c Settings, engine string) error {
	engineID, err := applicationID(engine)
	if err != nil {
		return err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	host, err := applicationID(filepath.Join(sys, "svchost.exe"))
	if err != nil {
		return err
	}
	carriers := []string{host, "system"}
	if c.SOCKS != "" {
		core, err := applicationID(c.Core)
		if err != nil {
			return err
		}
		carriers = []string{core}
	}
	peer := netip.MustParseAddr(c.Endpoint)
	for i, layer := range layers {
		if err := permit(s, layer, "routing engine", match(wf.FieldALEAppID, engineID)); err != nil {
			return err
		}
		if err := permit(s, layer, "local IPC", &wf.Match{Field: wf.FieldFlags, Op: wf.MatchTypeFlagsAllSet, Value: wf.ConditionFlagIsLoopback}); err != nil {
			return err
		}
		client, server := uint16(68), uint16(67)
		if i%2 == 1 {
			client, server = 546, 547
		}
		if err := permit(s, layer, "DHCP", match(wf.FieldALEAppID, host), match(wf.FieldIPProtocol, uint8(17)), match(wf.FieldIPLocalPort, client), match(wf.FieldIPRemotePort, server)); err != nil {
			return err
		}
		if peer.Is4() != (i%2 == 0) {
			continue
		}
		for _, id := range carriers {
			if err := permit(s, layer, "VPN peer", match(wf.FieldALEAppID, id), match(wf.FieldIPRemoteAddress, peer)); err != nil {
				return err
			}
		}
	}
	return nil
}

// WFP classifies the normalized image path. FwpmGetAppIdFromFileName
// preserves DOS short names, so resolve the open file before asking for its ID.
func applicationID(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	buf := make([]uint16, windows.MAX_PATH)
	for {
		n, err := windows.GetFinalPathNameByHandle(windows.Handle(file.Fd()), &buf[0], uint32(len(buf)), 0)
		if err != nil {
			return "", err
		}
		if n >= uint32(len(buf)) {
			buf = make([]uint16, n+1)
			continue
		}
		name := windows.UTF16ToString(buf[:n])
		if strings.HasPrefix(name, `\\?\UNC\`) {
			name = `\\` + strings.TrimPrefix(name, `\\?\UNC\`)
		} else {
			name = strings.TrimPrefix(name, `\\?\`)
		}
		return wf.AppID(name)
	}
}
