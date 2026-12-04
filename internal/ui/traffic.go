package ui

import (
	"context"
	"sync/atomic"
	"time"
)

type nicCounters struct {
	id             uint64
	Name           string
	Received, Sent uint64
}
type nicTraffic struct {
	Name           string
	Rx, Tx         float64
	Received, Sent uint64
}
type trafficPoint struct {
	At     int64
	Rx, Tx float64
}
type trafficSample struct {
	History    []trafficPoint
	Ready      bool
	Rx, Tx     float64
	Interfaces []nicTraffic
	At         int64
}
type trafficMonitor struct{ latest atomic.Pointer[trafficSample] }

func measureTraffic(prev, current []nicCounters, elapsed time.Duration) trafficSample {
	var s trafficSample
	byID := make(map[uint64]nicCounters, len(prev))
	for _, row := range prev {
		byID[row.id] = row
	}
	for _, row := range current {
		old, ok := byID[row.id]
		if !ok || elapsed <= 0 || row.Received < old.Received || row.Sent < old.Sent {
			continue
		}
		rx := float64(row.Received-old.Received) / elapsed.Seconds()
		tx := float64(row.Sent-old.Sent) / elapsed.Seconds()
		s.Ready = true
		s.Rx += rx
		s.Tx += tx
		s.Interfaces = append(s.Interfaces, nicTraffic{row.Name, rx, tx, row.Received, row.Sent})
	}
	return s
}

func (m *trafficMonitor) run(ctx context.Context) {
	prev := readTraffic()
	last := time.Now()
	var history []trafficPoint
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			rows := readTraffic()
			now := time.Now()
			s := measureTraffic(prev, rows, now.Sub(last))
			s.At = now.Unix()
			for len(history) > 0 && history[0].At <= s.At-60 {
				history = history[1:]
			}
			if s.Ready {
				history = append(history, trafficPoint{s.At, s.Rx, s.Tx})
			}
			s.History = append([]trafficPoint(nil), history...)
			m.latest.Store(&s)
			prev, last = rows, now
		}
	}
}
