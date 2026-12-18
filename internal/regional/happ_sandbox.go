package regional

import (
	"context"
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
	ErrHappSessionMissing  = errors.New("native_happ_session_missing")
	ErrHappSessionBusy     = errors.New("native_happ_session_busy")
	ErrHappExitUnconfirmed = errors.New("native_happ_exit_unconfirmed")
	ErrHappStopUnconfirmed = errors.New("native_happ_stop_unconfirmed")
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
	op      sync.Mutex
	verify  func() error
	stop    func(context.Context) error
	launch  func(context.Context) (NativeResult, error)
}

// HappSandboxes holds admission slots for per-launch relays. Existing
// user-created sandboxes and their settings are never reused for these relays.
type HappSandboxes struct {
	active atomic.Int32
	mu     sync.Mutex
	gates  map[string]*happSessionEntry
}

func (h *HappSandboxes) register(box string, entry *happSessionEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := strings.ToLower(box)
	if entry == nil {
		delete(h.gates, key)
		return
	}
	if h.gates == nil {
		h.gates = make(map[string]*happSessionEntry)
	}
	h.gates[key] = entry
}

func (h *HappSandboxes) entryFor(box string) *happSessionEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.gates[strings.ToLower(box)]
}

func (h *HappSandboxes) NetworkStatus(box string) string {
	if entry := h.entryFor(box); entry != nil {
		status, _ := entry.gate.status()
		return status
	}
	return ""
}

func (h *HappSandboxes) SetPaused(box string, paused bool) (string, error) {
	entry := h.entryFor(box)
	if entry == nil || entry.gate.ctx.Err() != nil {
		return "", ErrHappSessionMissing
	}
	if !entry.op.TryLock() {
		return "", ErrHappSessionBusy
	}
	defer entry.op.Unlock()
	if entry.gate.ctx.Err() != nil {
		return "", ErrHappSessionMissing
	}
	entry.gate.setPaused(paused)
	status, _ := entry.gate.status()
	return status, nil
}

func (h *HappSandboxes) Control(request context.Context, box string, restart bool) (NativeResult, error) {
	entry := h.entryFor(box)
	if entry == nil || entry.gate.ctx.Err() != nil || entry.stop == nil || entry.verify == nil || entry.launch == nil {
		return NativeResult{}, ErrHappSessionMissing
	}
	if !entry.op.TryLock() {
		return NativeResult{}, ErrHappSessionBusy
	}
	defer entry.op.Unlock()

	gate := entry.gate
	if gate.ctx.Err() != nil {
		return NativeResult{}, ErrHappSessionMissing
	}
	ctx, cancel := context.WithTimeout(request, 22*time.Second)
	defer cancel()
	stopCancellation := context.AfterFunc(gate.ctx, cancel)
	defer stopCancellation()

	if err := entry.verify(); err != nil {
		return NativeResult{}, err
	}
	// A refused preflight must not terminate the application the user still
	// has open. Verification does not change the current pause state.
	if restart && !gate.confirmExit(ctx) {
		return NativeResult{}, ErrHappExitUnconfirmed
	}
	if ctx.Err() != nil {
		return NativeResult{}, ctx.Err()
	}
	state, _ := gate.status()
	gate.setPaused(true)

	if err := entry.stop(ctx); err != nil {
		return NativeResult{}, err
	}
	if !restart {
		gate.close()
		return NativeResult{Box: entry.session.Box, Status: "stopped"}, nil
	}

	// Recheck after termination. A previously online EXE needs an open relay
	// at startup, while a manually paused session must stay paused.
	if state == "paused" {
		if !gate.confirmExit(ctx) {
			return NativeResult{}, ErrHappExitUnconfirmed
		}
	} else {
		gate.setPaused(false)
		status, _ := gate.status()
		if status != "allowed" {
			gate.setPaused(true)
			return NativeResult{}, ErrHappExitUnconfirmed
		}
	}
	result, err := entry.launch(ctx)
	if err != nil {
		gate.setPaused(true)
		return NativeResult{}, err
	}
	h.mu.Lock()
	entry.session.PID = result.PID
	h.mu.Unlock()
	return result, nil
}

func (h *HappSandboxes) Sessions() []HappSession {
	h.mu.Lock()
	type snapshotEntry struct {
		session HappSession
		gate    *webGate
	}
	entries := make([]snapshotEntry, 0, len(h.gates))
	for _, entry := range h.gates {
		entries = append(entries, snapshotEntry{entry.session, entry.gate})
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
		{"AutoDelete", "n"},
		{"AutoRemove", "n"},
		{"NetworkProxyResolveHostnames", "y"},
		{"NetworkUseProxy", fmt.Sprintf("*,Address=127.0.0.1;Port=%d;Auth=Yes;Login=%s;Password=%s", port, auth.login, auth.password)},
		{"NetworkAccess", "*,Block"},
		{"NetworkAccess", fmt.Sprintf("*,Allow;Port=%d;Address=127.0.0.1;Protocol=TCP", port)},
	}
}
