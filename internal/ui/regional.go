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
	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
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
		Proxy             string           `json:"proxy"`
		PreviousProxy     string           `json:"previous_proxy"`
		Revision          string           `json:"revision"`
		Action            string           `json:"action"`
		Target            string           `json:"target"`
		ID                string           `json:"id"`
		Name              string           `json:"name"`
		BlockedIPs        string           `json:"blocked_ips"`
		ExpectedExit      string           `json:"expected_exit"`
		Offline           bool             `json:"offline"`
		DiscoveredProxy   bool             `json:"discovered_proxy"`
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
	case "setup_status":
		writeJSON(w, map[string]any{"setup": regional.RegionalSetup(), "proxy": s.G.HappProxy()})
		return
	case "setup_discover_happ":
		scan, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		result, err := regional.DiscoverHappProxy(scan)
		if err != nil {
			respondError(http.StatusServiceUnavailable, "happ_discovery_unavailable")
			return
		}
		writeJSON(w, result)
		return
	case "setup_create_sandbox":
		name := strings.TrimSpace(action.Box)
		if err := regional.CreateSandbox(r.Context(), name, action.Offline); err != nil {
			status := http.StatusUnprocessableEntity
			if errors.Is(err, regional.ErrSandboxExists) {
				status = http.StatusConflict
			}
			respondError(status, err.Error())
			return
		}
		writeJSON(w, map[string]string{"box": name})
		return
	case "setup_probe", "setup_apply":
		proxy, parseErr := config.ParseHappProxy(action.Proxy)
		if parseErr != nil || proxy == nil {
			respondError(http.StatusBadRequest, "invalid_happ_proxy")
			return
		}
		if action.Action == "setup_apply" && s.G.HappProxy() != action.PreviousProxy {
			respondError(http.StatusConflict, "happ_proxy_changed")
			return
		}
		probe, probeErr := netwatch.HappIP(r.Context(), proxy, 4*time.Second)
		if probeErr != nil || !probe.Confirmed(2) {
			switch {
			case errors.Is(probeErr, netwatch.ErrHappSources), errors.Is(probeErr, netwatch.ErrHappMismatch), errors.Is(probeErr, netwatch.ErrHappFamily):
				respondError(http.StatusUnprocessableEntity, probeErr.Error())
			default:
				respondError(http.StatusUnprocessableEntity, "happ_proxy_unverified")
			}
			return
		}
		if r.Context().Err() != nil {
			return
		}
		if action.Action == "setup_apply" {
			if action.ExpectedExit != "" && probe.IP != action.ExpectedExit {
				respondError(http.StatusConflict, "happ_exit_changed")
				return
			}
			if action.DiscoveredProxy {
				ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
				defer cancel()
				discovery, err := regional.DiscoverHappProxy(ctx)
				found := false
				for _, candidate := range discovery.Candidates {
					if candidate.Endpoint == proxy.String() {
						found = true
						break
					}
				}
				if err != nil || discovery.ScanIncomplete || !found {
					respondError(http.StatusConflict, "happ_proxy_owner_unverified")
					return
				}
			}
			now := time.Now()
			if err := s.G.SaveHappProxy(now, action.PreviousProxy, proxy.String()); err != nil {
				if errors.Is(err, guard.ErrHappProxyChanged) {
					respondError(http.StatusConflict, "happ_proxy_changed")
				} else {
					respondError(http.StatusInternalServerError, "happ_proxy_save_failed")
				}
				return
			}
			s.G.HandleHappProbe(now, proxy.String(), []string{probe.IP})
		}
		writeJSON(w, map[string]any{"ip": probe.IP, "proxy": proxy.String()})
		return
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
			result, err = s.browser.Launch(ctx, current.Directory(app.Dir()), target, proxy, strings.TrimSpace(action.ExpectedExit), action.BlockedIPs, action.Profile)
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
	case "application_add", "application_update", "application_remove":
		var apps []regional.Application
		id := action.ID
		if action.Action == "application_add" {
			id = ""
		} else if id == "" {
			respondError(http.StatusBadRequest, "saved application was not found")
			return
		}
		apps, err = regional.UpdateApplications(app.Dir(), regional.Application{
			ID: id, Name: action.Name, Path: target, Box: strings.TrimSpace(action.Box),
			ExpectedExit: action.ExpectedExit, BlockedIPs: action.BlockedIPs,
		}, action.Action == "application_remove")
		if err == nil {
			writeJSON(w, map[string]any{"applications": apps})
			return
		}
	case "sandbox_processes":
		var snapshot regional.SandboxSnapshot
		snapshot, err = regional.ReadSandboxSnapshot(r.Context(), strings.TrimSpace(action.Box))
		if err == nil {
			s.launches.Annotate(&snapshot)
			snapshot.Network = s.happSandboxes.NetworkStatus(snapshot.Box)
			writeJSON(w, snapshot)
			return
		}
	case "native_happ_pause", "native_happ_resume":
		state, err := s.happSandboxes.SetPaused(strings.TrimSpace(action.Box), action.Action == "native_happ_pause")
		if err != nil {
			status := http.StatusNotFound
			if errors.Is(err, regional.ErrHappSessionBusy) {
				status = http.StatusConflict
			}
			respondError(status, err.Error())
			return
		}
		writeJSON(w, map[string]string{"network": state})
		return
	case "native_happ_stop", "native_happ_restart":
		result, err := s.happSandboxes.Control(r.Context(), strings.TrimSpace(action.Box), action.Action == "native_happ_restart")
		if err != nil {
			status := http.StatusPreconditionFailed
			if errors.Is(err, regional.ErrHappSessionMissing) {
				status = http.StatusNotFound
			} else if errors.Is(err, regional.ErrHappSessionBusy) {
				status = http.StatusConflict
			}
			respondError(status, err.Error())
			return
		}
		s.launches.Record(result)
		writeJSON(w, map[string]any{"native": result})
		return
	case "native_happ":
		var result regional.NativeResult
		result, err = s.happSandboxes.Launch(ctx, r.Context(), target, s.G.HappProxy(),
			strings.TrimSpace(action.ExpectedExit), action.BlockedIPs)
		if err == nil {
			s.launches.Record(result)
			writeJSON(w, map[string]any{"native": result, "happSandbox": true})
			return
		}
	case "native":
		if !action.UseWindowsNetwork && !action.Offline {
			respondError(http.StatusPreconditionFailed, "Protected EXE launch is unavailable: the available network policy cannot isolate this Sandboxie session")
			return
		}
		var result regional.NativeResult
		if action.UseWindowsNetwork && action.Offline {
			respondError(http.StatusBadRequest, "Choose one network mode")
			return
		}
		if action.Offline {
			result, err = regional.ConfirmedOfflineLaunch(r.Context(), target, strings.TrimSpace(action.Box))
		} else {
			result, err = regional.ConfirmedNativeLaunch(r.Context(), target, strings.TrimSpace(action.Box))
		}
		if err == nil {
			s.launches.Record(result)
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
