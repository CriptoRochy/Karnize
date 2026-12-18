package regional

import (
	"slices"
	"strings"
	"sync"
	"time"
)

type SandboxProcess struct {
	PID            uint32     `json:"pid"`
	Name           string     `json:"name,omitempty"`
	StartedAt      *time.Time `json:"startedAt,omitempty"`
	ObservedLaunch bool       `json:"observedLaunch"`
}

type SandboxSnapshot struct {
	Network   string           `json:"network,omitempty"`
	Box       string           `json:"box"`
	Processes []SandboxProcess `json:"processes"`
	CheckedAt time.Time        `json:"checkedAt"`
}

type launchObservation struct {
	box     string
	pid     uint32
	started time.Time
}

// LaunchObservations correlates confirmed launch results with later process
// snapshots. A PID alone can be reused by an unrelated process.
type LaunchObservations struct {
	mu      sync.Mutex
	entries []launchObservation
}

func (l *LaunchObservations) Record(result NativeResult) {
	if result.Status != "confirmed" || result.PID == 0 || result.started.IsZero() {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, launchObservation{result.Box, result.PID, result.started})
	if len(l.entries) > 256 {
		l.entries = slices.Clone(l.entries[len(l.entries)-256:])
	}
}

func (l *LaunchObservations) Annotate(snapshot *SandboxSnapshot) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range snapshot.Processes {
		p := &snapshot.Processes[i]
		p.ObservedLaunch = p.StartedAt != nil && slices.ContainsFunc(l.entries, func(entry launchObservation) bool {
			return entry.pid == p.PID && entry.started.Equal(*p.StartedAt) && strings.EqualFold(entry.box, snapshot.Box)
		})
	}
}
