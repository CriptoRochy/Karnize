package regional

import (
	"testing"
	"time"
)

func TestLaunchObservationsRequireMatchingIdentity(t *testing.T) {
	var observations LaunchObservations
	start := time.Now().UTC()
	reused := start.Add(time.Minute)
	observations.Record(NativeResult{Box: "Karnize", Status: "confirmed", PID: 17, started: start})
	observations.Record(NativeResult{Box: "Karnize", Status: "unconfirmed", PID: 18, started: start})
	observations.Record(NativeResult{Box: "Karnize", Status: "confirmed", PID: 19})
	snapshot := SandboxSnapshot{Box: "karnize", Processes: []SandboxProcess{
		{PID: 17, StartedAt: &start},
		{PID: 17, StartedAt: &reused},
		{PID: 17},
		{PID: 18, StartedAt: &start},
		{PID: 19, StartedAt: &start},
	}}
	observations.Annotate(&snapshot)
	for i, p := range snapshot.Processes {
		if p.ObservedLaunch != (i == 0) {
			t.Fatalf("unexpected match for process %d: %+v", i, p)
		}
	}
	snapshot.Box = "OtherBox"
	observations.Annotate(&snapshot)
	if snapshot.Processes[0].ObservedLaunch {
		t.Fatal("matched process in another sandbox")
	}
}
