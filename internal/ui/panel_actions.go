package ui

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/happ"
)

type action struct {
	Op        string          `json:"op"`
	Value     string          `json:"value"`
	App       string          `json:"app"`
	Minutes   int             `json:"minutes"`
	IPs       []string        `json:"ips"`
	Countries []string        `json:"countries"`
	Settings  json.RawMessage `json:"settings"`
}

func happProfile(w http.ResponseWriter, r *http.Request) {
	var rules happ.DomainRules
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&rules); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	link, err := rules.ProfileLink()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"link": link})
}

func (s *Server) do(w http.ResponseWriter, r *http.Request) {
	var a action
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.apply(a); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) apply(a action) error {
	now := time.Now()
	g := s.G
	switch a.Op {
	case "allow_current_ip":
		g.AllowCurrentIP(now)
	case "allow_current_country":
		g.AllowCurrentCountry(now)
	case "add_ip", "remove_ip", "add_country", "remove_country":
		return s.editAllow(now, a)
	case "toggle_app":
		g.ToggleApp(now, a.App)
	case "set_rule":
		return s.setRule(now, a)
	case "remove_rule":
		g.Update(now, func(c *config.Config) { delete(c.AppRules, a.App) })
	case "remove_custom":
		g.Update(now, func(c *config.Config) {
			c.CustomApps = slices.DeleteFunc(c.CustomApps, func(x config.CustomApp) bool { return strings.ToLower(x.Name) == a.App })
			delete(c.AppRules, a.App)
		})
	case "add_custom":
		name := strings.TrimSpace(a.Value)
		var match []string
		for _, m := range a.IPs { // reused field: the match patterns
			if m = strings.TrimSpace(m); m != "" {
				match = append(match, m)
			}
		}
		if name == "" || len(match) == 0 {
			return errors.New(T("panel.err.custom"))
		}
		g.Update(now, func(c *config.Config) {
			c.CustomApps = append(c.CustomApps, config.CustomApp{Name: name, Match: match})
		})
	case "trust_network":
		if !g.TrustCurrentNetwork(now, a.Value) {
			return errors.New(T("panel.err.trust"))
		}
	case "untrust_network":
		g.Update(now, func(c *config.Config) {
			c.TrustedNetworks = slices.DeleteFunc(c.TrustedNetworks, func(n config.TrustedNetwork) bool { return n.ID == a.Value })
		})
	case "rename_network":
		g.Update(now, func(c *config.Config) {
			for i := range c.TrustedNetworks {
				if c.TrustedNetworks[i].ID == a.App && strings.TrimSpace(a.Value) != "" {
					c.TrustedNetworks[i].Name = strings.TrimSpace(a.Value)
				}
			}
		})
	case "pause":
		d := time.Duration(a.Minutes) * time.Minute
		if a.Minutes <= 0 {
			d = guard.Forever
		}
		g.Pause(now, d)
	case "unpause":
		g.Unpause(now)
	case "check_happ_now":
		if s.CheckHapp != nil {
			s.CheckHapp()
		}
	case "check_now":
		g.CheckNow(now)
	case "settings":
		return s.settings(now, a.Settings)
	case "autostart":
		return app.SetAutostart(a.Value == "on")
	case "open_config":
		return app.OpenFile(app.ConfigPath())
	case "open_log":
		return app.OpenFile(app.LogPath())
	case "report":
		return app.OpenURL(app.ReportURL(s.Version))
	case "open_url":
		if a.Value == app.RepoURL || strings.HasPrefix(a.Value, app.RepoURL+"/") {
			return app.OpenURL(a.Value)
		}
		return errors.New("unknown link")
	case "install_update":
		if s.InstallUpdate == nil {
			return errors.New("no update")
		}
		go s.InstallUpdate()
	default:
		return errors.New("unknown op " + a.Op)
	}
	return nil
}

func (s *Server) editAllow(now time.Time, a action) error {
	v := strings.TrimSpace(a.Value)
	switch a.Op {
	case "add_ip":
		if _, err := config.ParseIPOrNet(v); err != nil {
			return err
		}
	case "add_country":
		v = strings.ToUpper(v)
		if len(v) != 2 {
			return errors.New(T("panel.err.country"))
		}
	}
	target := func(c *config.Config) *config.Allow {
		if a.App == "" {
			return &c.Allow
		}
		r := c.AppRules[a.App]
		return &r
	}
	s.G.Update(now, func(c *config.Config) {
		if a.App != "" && c.AppRules == nil {
			c.AppRules = map[string]config.Allow{}
		}
		al := target(c)
		switch a.Op {
		case "add_ip":
			al.AddIP(v)
		case "remove_ip":
			al.RemoveIP(v)
		case "add_country":
			al.AddCountry(v)
		case "remove_country":
			al.RemoveCountry(v)
		}
		if a.App != "" {
			c.AppRules[a.App] = *al
		}
	})
	return nil
}

func (s *Server) setRule(now time.Time, a action) error {
	rule := config.Allow{}
	for _, ip := range a.IPs {
		if _, err := config.ParseIPOrNet(ip); err != nil {
			return err
		}
		rule.AddIP(ip)
	}
	for _, cc := range a.Countries {
		rule.AddCountry(cc)
	}
	if rule.IsEmpty() {
		// A rule that allows nothing would keep the app frozen forever; start from the shared list.
		rule = s.G.Snapshot(now).Config.Allow
	}
	s.G.Update(now, func(c *config.Config) {
		if c.AppRules == nil {
			c.AppRules = map[string]config.Allow{}
		}
		c.AppRules[a.App] = rule
	})
	return nil
}

func (s *Server) settings(now time.Time, raw json.RawMessage) error {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	profile, hasProfile := m["windows_vpn_profile"].(string)
	profile = strings.TrimSpace(profile)
	if err := config.ValidateVPNProfile(profile); err != nil {
		return err
	}
	poll, hasPoll := m["windows_vpn_poll"].(float64)
	if hasPoll && (poll < 5 || poll > 600 || poll != float64(int(poll))) {
		return errors.New("windows_vpn_poll: 5–600 s")
	}
	happProxy, editHapp := m["happ_proxy"].(string)
	if _, supplied := m["happ_proxy"]; supplied {
		if !editHapp {
			return errors.New("happ_proxy: expected a string")
		}
		happProxy = strings.TrimSpace(happProxy)
		if _, err := config.ParseHappProxy(happProxy); err != nil {
			return err
		}
	}
	num := func(k string, min int) (int, bool) {
		f, ok := m[k].(float64)
		if !ok {
			return 0, false
		}
		return max(int(f), min), true
	}
	var err error
	s.G.Update(now, func(c *config.Config) {
		if hasProfile {
			c.WindowsVPNProfile = profile
		}
		if hasPoll {
			c.WindowsVPNPoll = int(poll)
		}
		if editHapp {
			c.HappProxy = happProxy
		}
		if n, ok := num("grace", 0); ok {
			c.Grace = config.Duration(time.Duration(n) * time.Second)
		}
		if n, ok := num("close_timeout", 0); ok {
			c.CloseTimeout = config.Duration(time.Duration(n) * time.Second)
		}
		if n, ok := num("check_interval", 3); ok {
			c.CheckInterval = config.Duration(time.Duration(n) * time.Second)
		}
		if n, ok := num("min_agree", 1); ok {
			c.MinAgree = n
		}
		for k, dst := range map[string]*bool{
			"windows_vpn_start": &c.WindowsVPNStart, "windows_vpn_all_users": &c.WindowsVPNAllUsers,
			"freeze_on_network_change": &c.FreezeOnNetworkChange, "block_when_offline": &c.BlockWhenOffline,
			"happ_connect_on_start": &c.HappConnectOnStart, "route_check": &c.RouteCheck, "check_ipv6": &c.CheckIPv6, "notifications": &c.Notifications, "auto_update": &c.AutoUpdate, "update_check": &c.UpdateCheck,
		} {
			if v, ok := m[k].(bool); ok {
				*dst = v
			}
		}
		for _, field := range []struct {
			key     string
			dst     *string
			allowed []string
		}{
			{"dns_check", &c.DNSCheck, []string{"warn", "block", "off"}},
			{"menubar", &c.MenuBar, []string{"ip", "country", "icon"}},
			{"language", &c.Language, []string{"auto", "ru", "en"}},
		} {
			value, ok := m[field.key].(string)
			if !ok {
				continue
			}
			if !slices.Contains(field.allowed, value) {
				err = errors.New("bad " + field.key + ": " + strconv.Quote(value))
				continue
			}
			*field.dst = value
			if field.key == "language" {
				Lang = app.Language(value)
				config.CommentLang = Lang
			}
		}
	})
	return err
}
