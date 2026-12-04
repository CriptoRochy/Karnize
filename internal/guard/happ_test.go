package guard

import "testing"

func TestHappMonitorRecoversAndDiscardsOldEndpoint(t *testing.T) {
	h := newHarness(t, vpnIP)
	h.probe(vpnIP, "DE")
	h.want(OK)
	cfg := h.g.Snapshot(h.now).Config
	cfg.HappProxy = "http://127.0.0.1:10809"
	h.g.SetConfig(h.now, cfg)
	h.g.HandleHappProbe(h.now, cfg.HappProxy, nil)
	if !h.had(EvHappUnavailable) {
		t.Fatal("missing failure event")
	}
	h.want(OK)
	h.g.HandleHappProbe(h.now, cfg.HappProxy, []string{vpnIP})
	if s := h.g.Snapshot(h.now); !s.Happ.Checked || len(s.Happ.IPs) != 1 || s.Happ.IPs[0] != vpnIP || !h.had(EvHappReachable) {
		t.Fatalf("recovery was not reported: %+v", s.Happ)
	}
	old := cfg.HappProxy
	cfg.HappProxy = "socks5://127.0.0.1:10808"
	h.g.SetConfig(h.now, cfg)
	h.g.HandleHappProbe(h.now, old, []string{vpnIP})
	if s := h.g.Snapshot(h.now); s.Happ.Checked {
		t.Fatalf("stale result accepted after config changed: %+v", s.Happ)
	}
}

func TestWindowsVPNStatusMatchesPhonebook(t *testing.T) {
	h := newHarness(t, vpnIP)
	cfg := h.g.Snapshot(h.now).Config
	cfg.WindowsVPNProfile = "Office"
	h.g.SetConfig(h.now, cfg)
	h.g.SetVPNStatus("Office", false, "connected")
	if h.g.Snapshot(h.now).WindowsVPNStatus != "connected" {
		t.Fatal("missing status")
	}
	cfg.WindowsVPNAllUsers = true
	h.g.SetConfig(h.now, cfg)
	h.g.SetVPNStatus("Office", false, "disconnected")
	if h.g.Snapshot(h.now).WindowsVPNStatus != "" {
		t.Fatal("old phone book status leaked")
	}
}
