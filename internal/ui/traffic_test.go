package ui

import (
	"testing"
	"time"
)

func TestTrafficCounterChanges(t *testing.T) {
	old := []nicCounters{{1, "wifi", 200, 100}, {2, "ethernet", 500, 100}}
	rows := []nicCounters{{3, "new", 900, 700}, {1, "wifi", 260, 120}, {2, "ethernet", 5, 102}}
	got := measureTraffic(old, rows, 2*time.Second)
	if !got.Ready || got.Rx != 30 || got.Tx != 10 || len(got.Interfaces) != 1 {
		t.Fatalf("unexpected sample: %+v", got)
	}
}
