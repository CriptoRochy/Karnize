package app

import (
	"context"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/deviceroute"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

const (
	tick    = 500 * time.Millisecond
	cfgPoll = 2 * time.Second
)

// Runner owns the guard and feeds it time, IP checks and config edits.
type Runner struct {
	G             *guard.Guard
	results       chan guard.ProbeResult
	happResults   chan happObservation
	happRequests  chan struct{}
	probeHapp     func(context.Context, *url.URL, time.Duration) (netwatch.IPResult, error)
	geo           *netwatch.Geo
	ctx           context.Context
	modMu         sync.Mutex // save runs on the menu's goroutine too
	cfgMod        time.Time
	OnConfigError func(error)
}

// firstRun says config.yaml was just created: the first IP seen becomes the allowed one.
func NewRunner(ctx context.Context, cfg *config.Config, firstRun bool) *Runner {
	r := &Runner{results: make(chan guard.ProbeResult, 4), happResults: make(chan happObservation), happRequests: make(chan struct{}, 1), probeHapp: netwatch.HappIP, geo: netwatch.NewGeo(), ctx: ctx}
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

// Run blocks until ctx is cancelled, then un-freezes everything.
func (r *Runner) Run() {
	go r.watchHapp()
	go r.watchWindowsVPN()
	t := time.NewTicker(tick)
	defer t.Stop()
	cp := time.NewTicker(cfgPoll)
	defer cp.Stop()
	defer r.G.Shutdown()
	changes := netwatch.Changes(r.ctx)
	last := time.Now()
	r.G.SetDeviceRouting(last, deviceroute.Status() == "active")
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
			r.G.HandleHappProbe(time.Now(), res.proxy, res.ips, res.elapsed)
		case now := <-cp.C:
			r.G.SetDeviceRouting(now, deviceroute.Status() == "active")
			r.reloadIfEdited(now)
		}
	}
}
