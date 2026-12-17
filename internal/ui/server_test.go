package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

type noProcs struct{}

func (noProcs) List() ([]procs.Proc, error) { return nil, nil }
func (noProcs) Freeze(procs.Proc) error     { return nil }
func (noProcs) Resume(procs.Proc) error     { return nil }
func (noProcs) Close(procs.Proc) error      { return nil }
func (noProcs) Kill(procs.Proc) error       { return nil }

func startServer(t *testing.T) (*Server, PanelInfo, *guard.Guard) {
	t.Setenv("KARNIZE_DIR", t.TempDir())
	cfg := config.Default()
	cfg.Allow.IPs = []string{"64.137.54.87"}
	var probeID uint64
	g := guard.New(cfg, guard.Deps{Fingerprint: func() (string, error) { return "x", nil }, StartProbe: func(id uint64, _ *config.Config) func() { probeID = id; return nil },
		Procs: noProcs{}, SaveConfig: func(*config.Config) error { return nil }})
	g.Step(time.Now())
	g.HandleProbe(time.Now(), guard.ProbeResult{ID: probeID, IP: "64.137.54.87", Country: "NL", Votes: 2})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	s := &Server{G: g, Stats: app.LoadStats(), Version: "1.2.0"}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	info, err := ReadPanelInfo()
	if err != nil {
		t.Fatal(err)
	}
	return s, info, g
}

func TestServerAuth(t *testing.T) {
	_, info, g := startServer(t)
	plain := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	// No token: refused.
	if r, _ := plain.Get(info.URL + "api/state"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.StatusCode)
	}
	// Wrong token: refused.
	if r, _ := plain.Get(info.URL + "?t=nope"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad token: %d", r.StatusCode)
	}
	// DNS rebinding: a foreign Host header is refused even with the token.
	req, _ := http.NewRequest("GET", info.URL+"?t="+info.Token, nil)
	req.Host = "evil.example:80"
	if r, _ := plain.Do(req); r.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign host: %d", r.StatusCode)
	}

	// The real flow: token in the URL -> cookie -> API works.
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	r, err := c.Get(info.URL + "?t=" + info.Token)
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("open panel: %v %d", err, r.StatusCode)
	}
	r, _ = c.Get(info.URL + "api/state")
	var st map[string]any
	_ = json.NewDecoder(r.Body).Decode(&st)
	if st["status"] != "ok" || st["ip"] != "64.137.54.87" {
		t.Fatalf("state: %v", st)
	}

	// A POST from another origin (a site the user visits) is refused even with the cookie.
	post := func(origin, body string) int {
		req, _ := http.NewRequest("POST", info.URL+"api/do", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		r, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return r.StatusCode
	}
	if code := post("https://evil.example", `{"op":"pause","minutes":0}`); code != http.StatusForbidden {
		t.Fatalf("cross-site post: %d", code)
	}
	if g.Snapshot(time.Now()).Paused() {
		t.Fatal("cross-site post paused protection")
	}
	// From the panel itself it works.
	if code := post(strings.TrimSuffix(info.URL, "/"), `{"op":"add_country","value":"de"}`); code != 200 {
		t.Fatalf("panel post: %d", code)
	}
	if got := g.Snapshot(time.Now()).Config.Allow.Countries; len(got) != 1 || got[0] != "DE" {
		t.Fatalf("countries %v", got)
	}
	if code := post(strings.TrimSuffix(info.URL, "/"), `{"op":"add_ip","value":"not an ip"}`); code != http.StatusBadRequest {
		t.Fatalf("bad ip accepted: %d", code)
	}
}

func TestHappPanelAPI(t *testing.T) {
	_, info, g := startServer(t)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 3 * time.Second}
	res, err := client.Get(info.URL + "?t=" + info.Token)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("panel open: %d", res.StatusCode)
	}

	post := func(path, body string) (int, map[string]string) {
		t.Helper()
		req, err := http.NewRequest("POST", info.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", strings.TrimSuffix(info.URL, "/"))
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if path == "api/do" && res.StatusCode == http.StatusOK {
			return res.StatusCode, nil
		}
		var result map[string]string
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, result
	}
	const proxy = "socks5://127.0.0.1:10808"
	if status, _ := post("api/do", `{"op":"settings","settings":{"happ_proxy":"`+proxy+`"}}`); status != http.StatusOK {
		t.Fatalf("setting save: %d", status)
	}
	if status, _ := post("api/do", `{"op":"settings","settings":{"happ_proxy":"http://192.0.2.1:80"}}`); status != http.StatusBadRequest {
		t.Fatalf("remote endpoint accepted: %d", status)
	}
	if got := g.HappProxy(); got != proxy {
		t.Fatalf("invalid update replaced valid proxy: %q", got)
	}
	status, profile := post("api/happ-profile", `{"proxy":"example.com","block":"*.ads.example.com"}`)
	if status != http.StatusOK || !strings.HasPrefix(profile["link"], "happ://routing/add/") {
		t.Fatalf("profile export: %d %v", status, profile)
	}
	if status, _ := post("api/happ-profile", `{"proxy":"*.example.com","block":"ads.example.com"}`); status != http.StatusBadRequest {
		t.Fatalf("conflicting rules accepted: %d", status)
	}
}

func TestRegionRejectsUnauthenticatedLaunch(t *testing.T) {
	_, info, _ := startServer(t)
	req, err := http.NewRequest(http.MethodPost, info.URL+"api/region", strings.NewReader(`{"action":"native"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", strings.TrimSuffix(info.URL, "/"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated regional launch returned %d", resp.StatusCode)
	}
}
