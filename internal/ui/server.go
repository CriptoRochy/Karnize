package ui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/regional"
)

//go:embed panel
var panelFiles embed.FS

// Server is the local API behind the Karnize panel. It listens on 127.0.0.1 only,
// and every request needs the random token from panel.json (readable by the user
// only), so neither another site in a browser nor another user can reach it.
type Server struct {
	CheckHapp     func()
	traffic       trafficMonitor
	browser       regional.Browser
	launches      regional.LaunchObservations
	happSandboxes regional.HappSandboxes
	G             *guard.Guard
	Stats         *app.Stats
	Version       string
	// Optional hooks the tray provides.
	UpdateAvailable func() string
	InstallUpdate   func()

	token string
	addr  string
}

const cookieName = "karnize"

// PanelInfo is what `karnize panel` reads to find the server.
type PanelInfo struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func panelInfoPath() string { return filepath.Join(app.Dir(), "panel.json") }

// ReadPanelInfo returns the address of the running Karnize's panel.
func ReadPanelInfo() (PanelInfo, error) {
	var p PanelInfo
	b, err := os.ReadFile(panelInfoPath())
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(b, &p)
}

// Start listens on a random local port and serves until ctx ends.
func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	s.token = hex.EncodeToString(b)
	s.addr = ln.Addr().String()
	info, _ := json.Marshal(PanelInfo{URL: "http://" + s.addr + "/", Token: s.token})
	if err := os.WriteFile(panelInfoPath(), info, 0o600); err != nil {
		ln.Close()
		return err
	}

	if runtime.GOOS == "windows" {
		go s.traffic.run(ctx)
	}
	mux := http.NewServeMux()
	static, _ := fs.Sub(panelFiles, "panel")
	mux.Handle("GET /", http.FileServer(http.FS(static)))
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/countries", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, countryList()) })
	mux.HandleFunc("POST /api/do", s.do)
	mux.HandleFunc("GET /api/region", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, regionProfile())
	})
	mux.HandleFunc("POST /api/region", func(w http.ResponseWriter, r *http.Request) {
		s.regionAction(ctx, w, r)
	})
	mux.HandleFunc("POST /api/happ-profile", happProfile)

	srv := &http.Server{Handler: s.guardRequest(mux), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = os.Remove(panelInfoPath())
		_ = srv.Close()
	}()
	go func() { _ = srv.Serve(ln) }()
	return nil
}

// guardRequest checks the Host (against DNS rebinding), the token, and for
// POSTs the Origin (against cross-site requests).
func (s *Server) guardRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.addr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if t := r.URL.Query().Get("t"); t != "" && s.tokenOK(t) {
			// First open: trade the token in the URL for a cookie and drop it from the address.
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		c, err := r.Cookie(cookieName)
		if err != nil || !s.tokenOK(c.Value) {
			http.Error(w, "Откройте панель из меню Karnize. Open the panel from the Karnize menu.", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+s.addr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) tokenOK(t string) bool {
	return subtle.ConstantTimeCompare([]byte(t), []byte(s.token)) == 1
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
