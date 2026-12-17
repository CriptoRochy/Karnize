package ui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/regional"
)

func regionalPath() string { return filepath.Join(app.Dir(), "region.json") }

func regionProfile() map[string]any {
	p, err := regional.Load(regionalPath())
	if err != nil {
		return map[string]any{"profile": regional.Default(), "error": err.Error()}
	}
	return map[string]any{"profile": p}
}

func (s *Server) regionAction(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	respondError := func(status int, message string) {
		w.WriteHeader(status)
		writeJSON(w, map[string]string{"error": message})
	}
	if runtime.GOOS != "windows" {
		respondError(http.StatusNotImplemented, "Regional launch is supported on Windows")
		return
	}
	var action struct {
		Action  string           `json:"action"`
		Target  string           `json:"target"`
		Box     string           `json:"box"`
		Profile regional.Profile `json:"profile"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if err := d.Decode(&action); err != nil || d.Decode(new(any)) != io.EOF {
		respondError(http.StatusBadRequest, "Invalid regional request")
		return
	}
	target := strings.TrimSpace(action.Target)
	var err error
	switch action.Action {
	case "save":
		err = regional.Save(regionalPath(), action.Profile)
	case "web":
		if err = action.Profile.Validate(); err == nil {
			proxy := s.G.Snapshot(time.Now()).Config.HappProxy
			var result regional.LaunchResult
			result, err = s.browser.Launch(ctx, app.Dir(), target, proxy, action.Profile)
			if err == nil {
				writeJSON(w, result)
				return
			}
		}
	case "native":
		err = regional.LaunchNative(target, strings.TrimSpace(action.Box))
	default:
		respondError(http.StatusBadRequest, "Unknown regional action")
		return
	}
	if err != nil {
		respondError(http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, struct{}{})
}
