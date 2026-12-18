package ui

import (
	"net/http"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/deviceroute"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

type countryJSON struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Flag string `json:"flag"`
}

func countryOf(cc string) *countryJSON {
	if cc == "" {
		return nil
	}
	return &countryJSON{Code: cc, Name: CountryName(cc), Flag: Flag(cc)}
}

type ruleJSON struct {
	IPs       []string      `json:"ips"`
	Countries []countryJSON `json:"countries"`
}

func ruleOf(a config.Allow) ruleJSON {
	r := ruleJSON{IPs: append([]string{}, a.IPs...), Countries: []countryJSON{}}
	for _, cc := range a.Countries {
		r.Countries = append(r.Countries, *countryOf(cc))
	}
	return r
}

type appJSON struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Custom  bool      `json:"custom"`
	Match   []string  `json:"match,omitempty"`
	Enabled bool      `json:"enabled"`
	Running bool      `json:"running"`
	Status  string    `json:"status"`
	Reason  string    `json:"reason,omitempty"`
	Rule    *ruleJSON `json:"rule"`
}

func panelStatus(s guard.Snapshot) string {
	if s.Paused() {
		return "paused"
	}
	return statusName(s.Status)
}

func panelApps(snap guard.Snapshot) []appJSON {
	running := make(map[string]bool, len(snap.Running))
	for _, p := range snap.Running {
		running[p.AppID] = true
	}

	type groupState struct{ status, reason string }
	groups := map[string]groupState{}
	for _, group := range snap.Groups {
		status := statusName(group.Status)
		reason := ""
		if group.Reason != guard.NoReason {
			reason = reasonText(group.Reason)
		}
		for _, name := range group.Apps {
			state := groups[name]
			state.status = status
			if reason != "" {
				state.reason = reason
			}
			groups[name] = state
		}
	}

	cfg := snap.Config
	var apps []appJSON
	add := func(entry appJSON) {
		state := groups[entry.Name]
		entry.Running = running[entry.ID]
		entry.Status, entry.Reason = state.status, state.reason
		if rule, ok := cfg.AppRules[entry.ID]; ok {
			value := ruleOf(rule)
			entry.Rule = &value
		}
		apps = append(apps, entry)
	}
	for _, preset := range procs.Presets {
		add(appJSON{ID: preset.ID, Name: preset.Name, Enabled: slices.Contains(cfg.Apps, preset.ID)})
	}
	for _, custom := range cfg.CustomApps {
		add(appJSON{ID: strings.ToLower(custom.Name), Name: custom.Name, Match: custom.Match, Custom: true, Enabled: true})
	}
	return apps
}

func (s *Server) state(w http.ResponseWriter, _ *http.Request) {
	now := time.Now()
	snap := s.G.Snapshot(now)
	cfg := snap.Config
	var hist []map[string]string
	for i := len(snap.History) - 1; i >= 0; i-- {
		e := snap.History[i]
		line := EventLine(e)
		hist = append(hist, map[string]string{"time": e.At.Local().Format("15:04:05"), "date": e.At.Local().Format("02.01"),
			"text": strings.TrimSpace(line[strings.Index(line, " ")+1:]), "kind": eventKind(e.Kind)})
	}
	var trusted []map[string]any
	for _, n := range cfg.TrustedNetworks {
		trusted = append(trusted, map[string]any{"name": n.Name, "id": n.ID, "current": n.ID == snap.NetID})
	}
	update := ""
	if s.UpdateAvailable != nil {
		update = s.UpdateAvailable()
	}
	pausedUntil := ""
	if snap.Paused() {
		if snap.PausedUntil.Sub(now) > 24*time.Hour {
			pausedUntil = "forever"
		} else {
			pausedUntil = snap.PausedUntil.Format("15:04")
		}
	}
	writeJSON(w, map[string]any{
		"routerStatus": deviceroute.Status(), "lang": Lang, "goos": runtime.GOOS, "version": s.Version,
		"status": panelStatus(snap), "statusText": StatusLine(snap), "reason": reasonKey(snap.Reason), "reasonText": reasonText(snap.Reason),
		"graceLeft": int(snap.GraceLeft.Seconds()), "paused": snap.Paused(), "pausedUntil": pausedUntil,
		"ip": snap.IP, "country": countryOf(snap.Country), "ip6": snap.IP6, "country6": countryOf(snap.Country6),
		"ipServiceResults": snap.ServiceIPs, "traffic": s.traffic.latest.Load(), "happ": snap.Happ, "regionalWebNetwork": s.browser.NetworkStatus(), "regionalHappSessions": s.happSandboxes.Sessions(), "routes": snap.Routes, "others": snap.Others, "offline": snap.Offline, "allowedNow": snap.AllowedNow,
		"dns": snap.DNS, "dnsCountry": countryOf(snap.DNSCountry), "dnsLeak": snap.DNSLeak,
		"netId": snap.NetID, "network": snap.Network, "trusted": trusted,
		"apps": panelApps(snap), "allow": ruleOf(cfg.Allow),
		"settings": map[string]any{
			"windows_vpn_profile": cfg.WindowsVPNProfile, "windows_vpn_start": cfg.WindowsVPNStart, "windows_vpn_all_users": cfg.WindowsVPNAllUsers, "windows_vpn_poll": cfg.WindowsVPNPoll, "windows_vpn_status": snap.WindowsVPNStatus,
			"grace": int(cfg.Grace.D().Seconds()), "close_timeout": int(cfg.CloseTimeout.D().Seconds()),
			"check_interval": int(cfg.CheckInterval.D().Seconds()), "min_agree": cfg.MinAgree,
			"freeze_on_network_change": cfg.FreezeOnNetworkChange, "block_when_offline": cfg.BlockWhenOffline,
			"happ_connect_on_start": cfg.HappConnectOnStart, "happ_proxy": cfg.HappProxy, "route_check": cfg.RouteCheck, "check_ipv6": cfg.CheckIPv6, "dns_check": cfg.DNSCheck, "notifications": cfg.Notifications,
			"menubar": cfg.MenuBar, "auto_update": cfg.AutoUpdate, "update_check": cfg.UpdateCheck, "language": cfg.Language,
		},
		"autostart": app.AutostartEnabled(),
		"stats":     map[string]any{"days": s.Stats.Last(14, now), "total": s.Stats.Total(), "session": snap.Counters},
		"history":   hist,
		"update":    update,
		"paths":     map[string]string{"config": app.ConfigPath(), "log": app.LogPath()},
	})
}

func reasonKey(r guard.Reason) string {
	return [...]string{"", "net", "ip", "offline", "v6", "unconf", "dns"}[r]
}

func eventKind(k guard.EventKind) string {
	switch k {
	case guard.EvFrozen, guard.EvDNSLeak, guard.EvHappUnavailable:
		return "warn"
	case guard.EvBlocked, guard.EvKilledNew, guard.EvOffline:
		return "bad"
	case guard.EvResumed, guard.EvUnblocked, guard.EvAutoAllowed, guard.EvAllowedIP, guard.EvAllowedCountry, guard.EvTrusted, guard.EvOnline, guard.EvHappReachable:
		return "good"
	}
	return "info"
}
