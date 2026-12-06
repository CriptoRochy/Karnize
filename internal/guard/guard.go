// Package guard is Karnize's core: it decides when the protected apps may run.
//
//	Starting ──first check──▶ OK ◀───────── allowed IP ──────────┐
//	                           │                                 │
//	         network changed / IP not allowed / offline          │
//	                           ▼                                 │
//	                        Suspect (apps frozen) ── grace ──▶ Blocked (apps closed)
//
// Suspect freezes the apps instead of killing them: if the right IP comes back
// within the grace period they continue as if nothing happened.
//
// Apps with their own rules (app_rules) form separate groups, each with its own
// state: Claude can be frozen while Cursor, allowed in more countries, runs on.
//
// Guard does no I/O of its own beyond Deps and is driven by Step and HandleProbe,
// so tests can run it on a fake clock.
package guard

import (
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

type Status int

const (
	Starting Status = iota // the first IP check hasn't finished
	OK                     // apps may run
	Suspect                // apps frozen, waiting for an allowed IP
	Blocked                // apps closed until an allowed IP is back
)

// worse orders statuses for the overall state shown in the menu.
func worse(a, b Status) bool {
	rank := [...]int{Starting: 1, OK: 0, Suspect: 2, Blocked: 3}
	return rank[a] > rank[b]
}

type Reason int

const (
	NoReason     Reason = iota
	NetChanged          // routine re-check after a network change
	IPNotAllowed        // the public IPv4 is not on the allow-list
	Offline             // no internet
	IPv6Leak            // IPv4 is fine, but there is a public IPv6 that isn't allowed
	Unconfirmed         // services disagree about the IP, or too few answered
	DNSLeak             // DNS lookups go out somewhere else than the VPN (dns_check: block)
)

const (
	// FastCheck is the re-check interval while something is wrong.
	FastCheck = 2 * time.Second
	// probeStuck guards against a check that never reports back.
	probeStuck = 30 * time.Second
	historyLen = 50
)

// Forever pauses until Karnize restarts.
const Forever = time.Duration(1<<63 - 1)

type ProbeResult struct {
	ID              uint64 // identifies the network check that produced this observation
	IP, Country     string
	ServiceIPs      map[string]string
	Responses       int
	OtherCountries  map[string]string
	Votes           int      // how many IP services agreed on IP
	Others          []string // other addresses some services reported
	IP6, Country6   string   // public IPv6, empty if there is none
	DNS, DNSCountry string   // public address of the DNS resolver in use
	NetID           string   // identifies the local network (the router's MAC)
	// Routes are what the protected services themselves saw, by trace URL;
	// a URL that didn't answer is missing.
	Routes map[string]Route
	Err    error
}

// Route is the IP and country one protected service sees.
type Route struct {
	IP, Country string
}

type Deps struct {
	Fingerprint func() (string, error)
	// StartProbe begins an IP check in the background; its result must come back through HandleProbe.
	StartProbe func(id uint64, c *config.Config) (cancel func())
	Procs      procs.Controller
	SaveConfig func(*config.Config) error
	Self       int
	// FirstRun: config.yaml was just created, so the first IP becomes the allowed one.
	// Only then: an allow-list the user emptied later must not quietly fill with the home IP.
	FirstRun bool
}

// group is a set of apps sharing one allow-list, with its own state.
type group struct {
	key        string // "" for the shared rules, else the app_rules key
	tgts       []procs.Target
	status     Status
	reason     Reason
	since      time.Time
	frozen     map[int]procs.Proc
	closing    map[int]time.Time
	running    []procs.Proc
	notifiedKO bool // "can't start" already said during this block
}

func newGroup(key string, st Status) *group {
	return &group{key: key, status: st, frozen: map[int]procs.Proc{}, closing: map[int]time.Time{}}
}

func (gr *group) names() []string {
	var n []string
	for _, t := range gr.tgts {
		n = append(n, t.Name)
	}
	return n
}

type Guard struct {
	deviceRouted bool
	mu           sync.Mutex
	d            Deps
	cfg          *config.Config
	groups       []*group

	ip, country    string
	ip6, cc6       string
	votes          int
	responses      int
	serviceIPs     map[string]string
	otherCountries map[string]string
	others         []string
	dns, dnsCC     string
	netID          string
	offline        bool
	lastFP         string
	haveFP         bool
	probeID        uint64
	cancelProbe    func()
	nextCheck      time.Time
	probing        bool
	probeStarted   time.Time
	pausedUntil    time.Time
	recovered      bool
	lastStep       time.Time
	dnsWarned      string
	routes         map[string]Route
	autoAllow      bool
	vpnStatus      string
	happ           HappState

	counters Counters
	history  []Event
	listener func(Snapshot, []Event)
	pending  []Event
	lastKey  string
}

// Counters are totals since Karnize started, for the statistics.
type Counters struct {
	Freezes, Saves, Blocks, Killed int
	FrozenSeconds                  float64
}

func New(cfg *config.Config, d Deps) *Guard {
	g := &Guard{d: d, autoAllow: d.FirstRun}
	g.setConfig(cfg)
	return g
}

// OnChange is called after every change with the new state and the events since the last call.
func (g *Guard) OnChange(f func(Snapshot, []Event)) {
	g.mu.Lock()
	g.listener = f
	g.mu.Unlock()
}

// setConfig applies a config and regroups the apps, keeping each group's state.
// It returns apps it un-froze because their rule went away and their new group is fine.
func (g *Guard) setConfig(c *config.Config) []procs.Proc {
	if g.cfg == nil || c.HappProxy != g.cfg.HappProxy {
		g.happ = HappState{}
	}
	if g.cfg == nil || c.WindowsVPNProfile != g.cfg.WindowsVPNProfile || c.WindowsVPNAllUsers != g.cfg.WindowsVPNAllUsers {
		g.vpnStatus = ""
	}
	g.cfg = c.Clone()
	all := procs.Targets(g.cfg)
	byKey := map[string][]procs.Target{}
	order := []string{""}
	for _, t := range all {
		key := ""
		if _, ok := g.cfg.AppRules[t.ID]; ok {
			key = t.ID
		}
		if _, seen := byKey[key]; !seen && key != "" {
			order = append(order, key)
		}
		byKey[key] = append(byKey[key], t)
	}
	old := map[string]*group{}
	for _, gr := range g.groups {
		old[gr.key] = gr
	}
	// A new group starts where the shared group is: reevaluateAll fixes it right
	// after, except while offline, and then the shared group's state is the right one.
	base := old[""]
	var groups []*group
	for _, key := range order {
		gr, ok := old[key]
		if !ok {
			gr = newGroup(key, Starting)
			if base != nil {
				gr.status, gr.reason, gr.since = base.status, base.reason, base.since
			}
		}
		delete(old, key)
		gr.tgts = byKey[key]
		groups = append(groups, gr)
	}
	g.groups = groups
	// Apps of a group that's gone move to the group that owns them now, so the
	// next evaluation resumes them with the usual notice; anything left is resumed.
	var resumed []procs.Proc
	for _, gone := range old {
		for pid, p := range gone.frozen {
			if to := g.ownerOf(p); to != nil && to.status != OK {
				to.frozen[pid] = p
			} else {
				_ = g.d.Procs.Resume(p)
				if gone.reason != NetChanged {
					resumed = append(resumed, p)
				}
			}
		}
	}
	return resumed
}

func (g *Guard) paused(now time.Time) bool { return now.Before(g.pausedUntil) }

func (g *Guard) allowFor(gr *group) config.Allow {
	if gr.key == "" {
		return g.cfg.Allow
	}
	return g.cfg.AppRules[gr.key]
}

func (g *Guard) emit(now time.Time, e Event) {
	e.At = now
	switch e.Kind {
	// A freeze or block with no protected app running hurt nothing: don't count it.
	case EvFrozen:
		if len(e.Apps) > 0 {
			g.counters.Freezes++
		}
	case EvResumed:
		g.counters.Saves++
	case EvBlocked:
		if len(e.Apps) > 0 {
			g.counters.Blocks++
		}
	case EvKilledNew:
		g.counters.Killed++
	}
	g.history = append(g.history, e)
	if len(g.history) > historyLen {
		g.history = g.history[len(g.history)-historyLen:]
	}
	g.pending = append(g.pending, e)
}

// publish must be called with g.mu held; it runs the listener without the lock.
func (g *Guard) publish(now time.Time) {
	s := g.snapshot(now)
	key := s.key()
	if key == g.lastKey && len(g.pending) == 0 {
		return
	}
	g.lastKey = key
	evs := g.pending
	g.pending = nil
	if f := g.listener; f != nil {
		g.mu.Unlock()
		f(s, evs)
		g.mu.Lock()
	}
}

// Step runs every ~500 ms and on OS network events: notices network changes,
// schedules checks, enforces the state.
func (g *Guard) Step(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.lastStep.IsZero() {
		if dt := now.Sub(g.lastStep).Seconds(); dt > 0 && dt < 5 && g.anyAlarm() {
			g.counters.FrozenSeconds += dt
		}
	}
	g.lastStep = now

	if fp, err := g.d.Fingerprint(); err == nil && (!g.haveFP || fp != g.lastFP) {
		g.stopProbe()
		if g.haveFP || g.ip != "" || g.offline {
			// Cached observations and router trust belong to the previous network.
			g.ip, g.country, g.ip6, g.cc6 = "", "", "", ""
			g.netID, g.dns, g.dnsCC = "", "", ""
			g.serviceIPs = nil
			g.others, g.otherCountries, g.routes = nil, nil, nil
			g.votes, g.responses, g.offline = 0, 0, false
			g.emit(now, Event{Kind: EvNetChanged})
			if g.cfg.FreezeOnNetworkChange && !g.deviceRouted && !g.paused(now) {
				for _, gr := range g.groups {
					if gr.status == OK {
						g.toSuspect(now, gr, NetChanged)
					}
				}
			}
		}
		g.lastFP, g.haveFP = fp, true
		g.nextCheck = now // check the IP right away
	}

	if !g.pausedUntil.IsZero() && !g.paused(now) {
		g.pausedUntil = time.Time{}
		g.emit(now, Event{Kind: EvUnpaused})
		g.nextCheck = now
	}

	if g.probing && now.Sub(g.probeStarted) > probeStuck {
		g.stopProbe()
	}
	if !g.probing && !now.Before(g.nextCheck) {
		g.probing = true
		g.probeStarted = now
		g.probeID++
		g.cancelProbe = g.d.StartProbe(g.probeID, g.cfg.Clone())
	}

	for _, gr := range g.groups {
		if gr.reason == NetChanged && !g.cfg.BlockWhenOffline {
			continue // a pending network check alone cannot justify closing the app
		}
		if gr.status == Suspect && now.Sub(gr.since) >= g.cfg.Grace.D() {
			g.toBlocked(now, gr)
		}
	}
	g.enforce(now)
	g.publish(now)
}

func (g *Guard) stopProbe() {
	if g.cancelProbe != nil {
		g.cancelProbe()
		g.cancelProbe = nil
	}
	g.probing = false
}

func (g *Guard) save() {
	if g.d.SaveConfig != nil {
		_ = g.d.SaveConfig(g.cfg.Clone())
	}
}

// SetDeviceRouting leaves processes runnable while system filtering owns egress.
func (g *Guard) SetDeviceRouting(now time.Time, active bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if active == g.deviceRouted {
		return
	}
	g.deviceRouted = active
	if active {
		for _, gr := range g.groups {
			g.toOK(now, gr)
		}
	} else {
		g.nextCheck = now
		if !g.paused(now) && g.cfg.FreezeOnNetworkChange {
			for _, gr := range g.groups {
				g.toSuspect(now, gr, NetChanged)
			}
		}
	}
	g.publish(now)
}
