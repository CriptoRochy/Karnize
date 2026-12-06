package guard

import (
	"time"

	"github.com/CriptoRochy/Karnize/internal/procs"
)

func (g *Guard) event(gr *group, kind EventKind, apps []string, notify bool) Event {
	ip, cc := g.addrFor(gr)
	return Event{Kind: kind, Reason: gr.reason, IP: ip, Country: cc, IP6: g.ip6, Country6: g.cc6,
		Others: g.others, DNS: g.dns, DNSCountry: g.dnsCC, Apps: apps, Dur: g.cfg.Grace.D(), Notify: notify}
}

func (g *Guard) toOK(now time.Time, gr *group) {
	switch gr.status {
	case Suspect:
		if len(gr.frozen) > 0 && gr.reason != NetChanged {
			g.emit(now, g.event(gr, EvResumed, procs.AppNames(mapValues(gr.frozen)), true))
		}
	case Blocked:
		g.emit(now, g.event(gr, EvUnblocked, gr.names(), true))
	}
	gr.status, gr.reason = OK, NoReason
	g.resume(gr)
	gr.closing = map[int]time.Time{}
}

func (g *Guard) toSuspect(now time.Time, gr *group, r Reason) {
	gr.status, gr.reason, gr.since = Suspect, r, now
	g.nextCheck = now
	g.enforce(now) // freeze right now, not on the next tick
	g.announceFrozen(now, gr)
}

// announceFrozen tells about the freeze unless it's a routine network-change check.
func (g *Guard) announceFrozen(now time.Time, gr *group) {
	if gr.reason == NetChanged {
		return
	}
	g.emit(now, g.event(gr, EvFrozen, procs.AppNames(mapValues(gr.frozen)), len(gr.frozen) > 0))
}

func (g *Guard) toBlocked(now time.Time, gr *group) {
	gr.status, gr.since, gr.notifiedKO = Blocked, now, false
	apps := procs.AppNames(mapValues(gr.frozen))
	for pid, p := range gr.frozen {
		_ = g.d.Procs.Close(p)
		gr.closing[pid] = now
	}
	gr.frozen = map[int]procs.Proc{}
	g.emit(now, g.event(gr, EvBlocked, apps, len(apps) > 0))
}

func (g *Guard) resume(gr *group) {
	for _, p := range gr.frozen {
		_ = g.d.Procs.Resume(p)
	}
	gr.frozen = map[int]procs.Proc{}
}

func (g *Guard) resumeAll() {
	for _, gr := range g.groups {
		g.resume(gr)
	}
}

// anyAlarm: apps are frozen because something is wrong (not the short freeze at start).
func (g *Guard) anyAlarm() bool {
	for _, gr := range g.groups {
		if gr.status == Suspect && gr.reason != NetChanged && len(gr.frozen) > 0 {
			return true
		}
	}
	return false
}

func (g *Guard) ownerOf(p procs.Proc) *group {
	for _, gr := range g.groups {
		if _, matched := procs.MatchTarget(p, gr.tgts, g.d.Self); matched {
			return gr
		}
	}
	return nil
}

// releaseUntargeted resumes frozen processes that no group claims any more.
func (g *Guard) releaseUntargeted() {
	for _, gr := range g.groups {
		for pid, p := range gr.frozen {
			if _, matched := procs.MatchTarget(p, gr.tgts, g.d.Self); !matched {
				_ = g.d.Procs.Resume(p)
				delete(gr.frozen, pid)
			}
		}
	}
}

func (g *Guard) enforce(now time.Time) {
	all, err := g.d.Procs.List()
	if err != nil {
		return
	}
	var tgts []procs.Target
	groupOf := map[string]*group{}
	for _, gr := range g.groups {
		tgts = append(tgts, gr.tgts...)
		for _, t := range gr.tgts {
			groupOf[t.ID] = gr
		}
	}
	// One pass over all targets, so a process (or a child) belongs to exactly one group.
	list := procs.Filter(all, tgts, g.d.Self)
	for _, gr := range g.groups {
		gr.running = nil
	}
	for _, p := range list {
		if gr := groupOf[p.AppID]; gr != nil {
			gr.running = append(gr.running, p)
		}
	}

	if !g.recovered {
		// If Karnize crashed while apps were frozen, they would stay frozen forever.
		g.recovered = true
		for _, p := range list {
			_ = g.d.Procs.Resume(p)
		}
	}

	for _, gr := range g.groups {
		g.enforceGroup(now, gr)
	}
}

func (g *Guard) enforceGroup(now time.Time, gr *group) {
	if g.deviceRouted || g.paused(now) || gr.status == OK {
		g.resume(gr)
		return
	}
	alive := map[int]bool{}
	var started []procs.Proc
	for _, p := range gr.running {
		alive[p.PID] = true
		switch gr.status {
		case Starting, Suspect:
			if _, ok := gr.frozen[p.PID]; !ok {
				if g.d.Procs.Freeze(p) == nil {
					gr.frozen[p.PID] = p
				}
			}
		case Blocked:
			if t, ok := gr.closing[p.PID]; ok {
				if now.Sub(t) >= g.cfg.CloseTimeout.D() {
					_ = g.d.Procs.Kill(p)
				}
				continue
			}
			// Started while blocked: nothing to save yet, so no polite close.
			_ = g.d.Procs.Kill(p)
			gr.closing[p.PID] = now
			started = append(started, p)
		}
	}
	for pid := range gr.frozen {
		if !alive[pid] {
			delete(gr.frozen, pid)
		}
	}
	for pid := range gr.closing {
		if !alive[pid] {
			delete(gr.closing, pid)
		}
	}
	if len(started) > 0 {
		g.emit(now, g.event(gr, EvKilledNew, procs.AppNames(started), !gr.notifiedKO))
		gr.notifiedKO = true
	}
}

// Shutdown un-freezes everything; called on exit.
func (g *Guard) Shutdown() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopProbe()
	g.resumeAll()
}

func mapValues(m map[int]procs.Proc) []procs.Proc {
	out := make([]procs.Proc, 0, len(m))
	for _, p := range m {
		out = append(out, p)
	}
	return out
}
