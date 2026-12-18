package ui

import (
	"context"
	"encoding/json"
	"errors"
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
		return map[string]any{"error": err.Error()}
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
		Revision          string           `json:"revision"`
		Action            string           `json:"action"`
		Target            string           `json:"target"`
		ID                string           `json:"id"`
		Name              string           `json:"name"`
		ExpectedExit      string           `json:"expected_exit"`
		UseWindowsNetwork bool             `json:"use_windows_network"`
		Box               string           `json:"box"`
		Profile           regional.Profile `json:"profile"`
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
	case "validate_export":
		if err = regional.ValidateProfileName(action.Name); err == nil {
			if err = action.Profile.Validate(); err == nil {
				writeJSON(w, map[string]any{"name": action.Name, "profile": action.Profile})
				return
			}
		}
	case "recover":
		var list regional.Profiles
		list, err = regional.RecoverProfiles(app.Dir())
		if err == nil {
			writeJSON(w, map[string]any{"profile": list.Current().Settings, "profiles": list})
			return
		}
	case "save", "select", "create", "import", "remove", "duplicate":
		var list regional.Profiles
		list, err = regional.UpdateProfiles(app.Dir(), action.Action, action.ID, action.Name, action.Profile, action.Revision)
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
			if action.ID != current.ID || action.Revision != list.Revision {
				respondError(http.StatusConflict, "active profile changed; reopen the regional panel")
				return
			}
			proxy := s.G.Snapshot(time.Now()).Config.HappProxy
			var result regional.LaunchResult
			result, err = s.browser.Launch(ctx, current.Directory(app.Dir()), target, proxy, strings.TrimSpace(action.ExpectedExit), action.Profile)
			if err == nil {
				writeJSON(w, result)
				return
			}
		}
	case "pick_exe":
		var path string
		path, err = regional.PickExecutable()
		if err == nil {
			writeJSON(w, map[string]string{"path": path})
			return
		}
	case "sandbox_list":
		var boxes []string
		boxes, err = regional.ListSandboxes()
		if err == nil {
			writeJSON(w, map[string]any{"boxes": boxes})
			return
		}
	case "discover_applications":
		writeJSON(w, map[string]any{"applications": regional.DiscoverApplications()})
		return
	case "applications":
		var apps []regional.Application
		apps, err = regional.ReadApplications(app.Dir())
		if err == nil {
			writeJSON(w, map[string]any{"applications": apps})
			return
		}
	case "application_add", "application_remove":
		var apps []regional.Application
		apps, err = regional.UpdateApplications(app.Dir(), action.ID, action.Name, target, strings.TrimSpace(action.Box), action.Action == "application_remove")
		if err == nil {
			writeJSON(w, map[string]any{"applications": apps})
			return
		}
	case "native":
		if !action.UseWindowsNetwork {
			respondError(http.StatusPreconditionFailed, "Protected EXE launch is unavailable: the available network policy cannot isolate this Sandboxie session")
			return
		}
		var result regional.NativeResult
		result, err = regional.ConfirmedNativeLaunch(r.Context(), target, strings.TrimSpace(action.Box))
		if err == nil {
			writeJSON(w, map[string]any{"native": result})
			return
		}
	default:
		respondError(http.StatusBadRequest, "Unknown regional action")
		return
	}
	if errors.Is(err, regional.ErrProfileConflict) {
		respondError(http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		respondError(http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, struct{}{})
}
