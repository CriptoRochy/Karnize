package regional

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrSandboxHappFeatures = errors.New("native_happ_features_unavailable")
	ErrSandboxHappPolicy   = errors.New("native_happ_policy_unverified")
	ErrSandboxHappLimit    = errors.New("native_happ_session_limit")
)

type HappSession struct {
	Box        string     `json:"box"`
	App        string     `json:"app"`
	PID        uint32     `json:"pid,omitempty"`
	ExpectedIP string     `json:"expectedIp"`
	Status     string     `json:"status"`
	CheckedAt  *time.Time `json:"checkedAt,omitempty"`
}

type happSessionEntry struct {
	session HappSession
	gate    *webGate
}

// HappSandboxes holds admission slots for per-launch relays. Existing
// user-created sandboxes and their settings are never reused for these relays.
type HappSandboxes struct {
	active atomic.Int32
	mu     sync.Mutex
	gates  map[string]happSessionEntry
}

func (h *HappSandboxes) setGate(session HappSession, gate *webGate) {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := strings.ToLower(session.Box)
	if gate == nil {
		delete(h.gates, key)
		return
	}
	if h.gates == nil {
		h.gates = make(map[string]happSessionEntry)
	}
	h.gates[key] = happSessionEntry{session, gate}
}

func (h *HappSandboxes) gateFor(box string) *webGate {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.gates[strings.ToLower(box)].gate
}

func (h *HappSandboxes) NetworkStatus(box string) string {
	if gate := h.gateFor(box); gate != nil {
		status, _ := gate.status()
		return status
	}
	return ""
}

func (h *HappSandboxes) SetPaused(box string, paused bool) (string, error) {
	gate := h.gateFor(box)
	if gate == nil || gate.ctx.Err() != nil {
		return "", errors.New("native_happ_session_missing")
	}
	gate.setPaused(paused)
	status, _ := gate.status()
	return status, nil
}

func (h *HappSandboxes) Sessions() []HappSession {
	h.mu.Lock()
	entries := make([]happSessionEntry, 0, len(h.gates))
	for _, entry := range h.gates {
		entries = append(entries, entry)
	}
	h.mu.Unlock()
	result := make([]HappSession, 0, len(entries))
	for _, entry := range entries {
		status, checked := entry.gate.status()
		if status == "closed" {
			continue
		}
		session := entry.session
		session.Status = status
		if !checked.IsZero() {
			session.CheckedAt = &checked
		}
		result = append(result, session)
	}
	slices.SortFunc(result, func(a, b HappSession) int { return strings.Compare(a.Box, b.Box) })
	return result
}

func happSandboxSettings(port uint16, auth socksCredentials) []sandboxSetting {
	return []sandboxSetting{
		{"AllowNetworkAccess", "y"},
		{"BlockNetworkFiles", "y"},
		{"NoSecurityIsolation", "n"},
		{"PromptForInternetAccess", "n"},
		{"UseProxyThreads", "n"},
		{"NetworkProxyResolveHostnames", "y"},
		{"NetworkUseProxy", fmt.Sprintf("*,Address=127.0.0.1;Port=%d;Auth=Yes;Login=%s;Password=%s", port, auth.login, auth.password)},
		{"NetworkAccess", "*,Block"},
		{"NetworkAccess", fmt.Sprintf("*,Allow;Port=%d;Address=127.0.0.1;Protocol=TCP", port)},
	}
}
