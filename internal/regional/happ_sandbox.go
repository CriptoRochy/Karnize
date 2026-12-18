package regional

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	ErrSandboxHappFeatures = errors.New("native_happ_features_unavailable")
	ErrSandboxHappPolicy   = errors.New("native_happ_policy_unverified")
	ErrSandboxHappLimit    = errors.New("native_happ_session_limit")
)

// HappSandboxes holds admission slots for per-launch relays. Existing
// user-created sandboxes and their settings are never reused for these relays.
type HappSandboxes struct {
	active atomic.Int32
	mu     sync.Mutex
	gates  map[string]*webGate
}

func (h *HappSandboxes) setGate(box string, gate *webGate) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if gate == nil {
		delete(h.gates, strings.ToLower(box))
		return
	}
	if h.gates == nil {
		h.gates = make(map[string]*webGate)
	}
	h.gates[strings.ToLower(box)] = gate
}

func (h *HappSandboxes) NetworkStatus(box string) string {
	h.mu.Lock()
	gate := h.gates[strings.ToLower(box)]
	h.mu.Unlock()
	if gate == nil {
		return ""
	}
	gate.mu.Lock()
	defer gate.mu.Unlock()
	if gate.allowed && gate.ctx.Err() == nil {
		return "allowed"
	}
	return "blocked"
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
