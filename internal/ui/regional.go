package ui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/regional"
)

func regionProfile() map[string]any {
	list, err := regional.ReadProfiles(app.Dir())
	if err != nil {
		return map[string]any{"profile": regional.Default(), "error": err.Error()}
	}
	return map[string]any{"profile": list.Current().Settings, "profiles": list}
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
		ID      string           `json:"id"`
		Name    string           `json:"name"`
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
	case "save", "select", "create", "import", "remove":
		var list regional.Profiles
		list, err = regional.UpdateProfiles(app.Dir(), action.Action, action.ID, action.Name, action.Profile)
		if err == nil {
			writeJSON(w, map[string]any{"profile": list.Current().Settings, "profiles": list})
			return
		}
	case "web":
		if err = action.Profile.Validate(); err == nil {
			list, loadErr := regional.ReadProfiles(app.Dir())
			if loadErr != nil {
				respondError(http.StatusInternalServerError, loadErr.Error())
				return
			}
			current := list.Current()
			if action.ID != current.ID {
				respondError(http.StatusConflict, "active profile changed; reopen the regional panel")
				return
			}
			proxy := s.G.Snapshot(time.Now()).Config.HappProxy
			var result regional.LaunchResult
			result, err = s.browser.Launch(ctx, current.Directory(app.Dir()), target, proxy, action.Profile)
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
