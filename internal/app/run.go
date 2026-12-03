package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

const (
	tick        = 500 * time.Millisecond
	cfgPoll     = 2 * time.Second
	cfgSettle   = 700 * time.Millisecond // a config edit must be this old before it's read
	httpTimeout = 4 * time.Second
)

type happObservation struct {
	proxy string
	ips   []string
}

// Runner owns the guard and feeds it time, IP checks and config edits.
type Runner struct {
	G             *guard.Guard
	results       chan guard.ProbeResult
	happResults   chan happObservation
	geo           *netwatch.Geo
	ctx           context.Context
	modMu         sync.Mutex // save runs on the menu's goroutine too
	cfgMod        time.Time
	OnConfigError func(error)
}

// firstRun says config.yaml was just created: the first IP seen becomes the allowed one.
func NewRunner(ctx context.Context, cfg *config.Config, firstRun bool) *Runner {
	r := &Runner{results: make(chan guard.ProbeResult, 4), happResults: make(chan happObservation), geo: netwatch.NewGeo(), ctx: ctx}
	if st, err := os.Stat(ConfigPath()); err == nil {
		r.cfgMod = st.ModTime()
	}
	r.G = guard.New(cfg, guard.Deps{
		Fingerprint: netwatch.Fingerprint,
		StartProbe:  r.probe,
		Procs:       procs.New(),
		SaveConfig:  r.save,
		Self:        os.Getpid(),
		FirstRun:    firstRun,
	})
	return r
}

func (r *Runner) probe(c *config.Config) {
	go func() {
		var res guard.ProbeResult
		var v6 netwatch.IPResult
		var err6 error = netwatch.ErrOffline
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			var v4 netwatch.IPResult
			v4, res.Err = netwatch.PublicIP(r.ctx, c.IPServices, httpTimeout, false)
			res.IP, res.Votes, res.Others = v4.IP, v4.Votes, v4.Others
		}()
		if c.CheckIPv6 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				// One answer is enough here: the point is to see whether IPv6 goes around the VPN.
				v6, err6 = netwatch.PublicIP(r.ctx, c.IPv6Services, httpTimeout, true)
			}()
		}
		if c.RouteCheck {
			if urls := procs.RouteURLs(procs.Targets(c)); len(urls) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					res.Routes = map[string]guard.Route{}
					for u, rt := range netwatch.Routes(r.ctx, urls, httpTimeout) {
						if rt.Country == "" { // loc=XX or Tor: ask the geo services like for any IP
							rt.Country = r.geo.Country(r.ctx, rt.IP, httpTimeout)
						}
						res.Routes[u] = guard.Route{IP: rt.IP, Country: rt.Country}
					}
				}()
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			res.NetID = netwatch.NetworkID()
			if c.DNSCheck != "off" {
				ctx, cancel := context.WithTimeout(r.ctx, httpTimeout)
				res.DNS = netwatch.DNSResolver(ctx)
				cancel()
			}
		}()
		wg.Wait()
		if res.Err == nil {
			res.Country = r.geo.Country(r.ctx, res.IP, httpTimeout)
		}
		if res.DNS != "" {
			res.DNSCountry = r.geo.Country(r.ctx, res.DNS, httpTimeout)
		}
		if err6 == nil {
			res.IP6 = v6.IP
			res.Country6 = r.geo.Country(r.ctx, v6.IP, httpTimeout)
		}
		select {
		case r.results <- res:
		case <-r.ctx.Done():
		}
	}()
}

func (r *Runner) save(c *config.Config) error {
	r.modMu.Lock()
	defer r.modMu.Unlock()
	err := config.Save(ConfigPath(), c)
	if st, e := os.Stat(ConfigPath()); e == nil {
		r.cfgMod = st.ModTime() // our own write is not an "edit" to reload
	}
	return err
}

func (r *Runner) reloadIfEdited(now time.Time) {
	r.modMu.Lock()
	st, err := os.Stat(ConfigPath())
	if err != nil || st.ModTime().Equal(r.cfgMod) {
		r.modMu.Unlock()
		return
	}
	// Many editors (and PowerShell's Set-Content) truncate the file first and write
	// it after. Read too early and an empty file parses as the defaults - Claude
	// protected, nothing allowed - and everything freezes for a moment. So the file
	// must have been left alone for a bit, and an empty one is never applied.
	if now.Sub(st.ModTime()) < cfgSettle {
		r.modMu.Unlock()
		return // the next poll picks it up
	}
	r.cfgMod = st.ModTime()
	r.modMu.Unlock()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return
	}
	if len(bytes.TrimSpace(data)) == 0 {
		Logf("config.yaml пуст - оставляю прежние настройки")
		return
	}
	c, err := config.Parse(data)
	if err != nil {
		Logf("config.yaml: %v", err)
		if r.OnConfigError != nil {
			r.OnConfigError(err)
		}
		return
	}
	Logf("config.yaml перечитан")
	r.G.SetConfig(now, c)
}

// watchHapp keeps checking the configured endpoint after Happ restarts.
func (r *Runner) watchHapp() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var previous string
	var next time.Time
	for {
		select {
		case <-r.ctx.Done():
			return
		case now := <-ticker.C:
			value := r.G.HappProxy()
			if value == "" || value == previous && now.Before(next) {
				previous = value
				continue
			}
			previous, next = value, now.Add(10*time.Second)
			proxy, err := config.ParseHappProxy(value)
			if err != nil {
				continue
			}
			result, err := netwatch.HappIP(r.ctx, proxy, httpTimeout)
			if r.ctx.Err() != nil {
				return
			}
			var ips []string
			if err == nil {
				ips = append([]string{result.IP}, result.Others...)
			}
			select {
			case r.happResults <- happObservation{proxy: value, ips: ips}:
			case <-r.ctx.Done():
				return
			}
		}
	}
}

// Run blocks until ctx is cancelled, then un-freezes everything.
func (r *Runner) Run() {
	go r.watchHapp()
	t := time.NewTicker(tick)
	defer t.Stop()
	cp := time.NewTicker(cfgPoll)
	defer cp.Stop()
	defer r.G.Shutdown()
	changes := netwatch.Changes(r.ctx)
	last := time.Now()
	r.G.Step(last)
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-changes:
			// The OS said the network changed: react now, not on the next tick.
			// Route sockets can be chatty, so at most one extra step per 100 ms.
			if now := time.Now(); now.Sub(last) >= 100*time.Millisecond {
				r.G.Step(now)
				last = now
			}
		case now := <-t.C:
			r.G.Step(now)
			last = now
		case res := <-r.results:
			r.G.HandleProbe(time.Now(), res)
		case res := <-r.happResults:
			r.G.HandleHappProbe(time.Now(), res.proxy, res.ips)
		case now := <-cp.C:
			r.reloadIfEdited(now)
		}
	}
}

// State is what `karnize status` reads from state.json.
type State struct {
	Updated   time.Time `json:"updated"`
	Status    string    `json:"status"`
	Line      string    `json:"line"`
	IP        string    `json:"ip"`
	Country   string    `json:"country"`
	Allowed   bool      `json:"allowed"`
	Apps      []string  `json:"running_apps"`
	Frozen    int       `json:"frozen"`
	PID       int       `json:"pid"`
	Paused    bool      `json:"paused"`
	ConfigLoc string    `json:"config"`
}

func WriteState(s State) {
	s.Updated = time.Now()
	s.PID = os.Getpid()
	s.ConfigLoc = ConfigPath()
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp := StatePath() + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, StatePath())
	}
}

func ReadState() (State, error) {
	var s State
	b, err := os.ReadFile(StatePath())
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}
