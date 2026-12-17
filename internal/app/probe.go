package app

import (
	"context"
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

const httpTimeout = 4 * time.Second

type happObservation struct {
	proxy   string
	ips     []string
	elapsed time.Duration
}

func (r *Runner) probe(id uint64, c *config.Config) func() {
	ctx, cancel := context.WithCancel(r.ctx)
	go func() {
		res := r.collectProbe(ctx, c)
		res.ID = id
		select {
		case r.results <- res:
		case <-ctx.Done():
		}
	}()
	return cancel
}

func (r *Runner) collectProbe(ctx context.Context, c *config.Config) guard.ProbeResult {
	var res guard.ProbeResult
	var wg sync.WaitGroup
	wg.Go(func() {
		var v4 netwatch.IPResult
		v4, res.Err = netwatch.PublicIP(ctx, c.IPServices, httpTimeout, false)
		res.ServiceIPs = v4.ServiceIPs
		res.IP, res.Votes, res.Others, res.Responses = v4.IP, v4.Votes, v4.Others, v4.Responses
		res.OtherCountries = make(map[string]string, len(v4.Others))
		var mu sync.Mutex
		var lookups sync.WaitGroup
		for _, ip := range v4.Others {
			lookups.Go(func() {
				cc := r.geo.Country(ctx, ip, httpTimeout)
				mu.Lock()
				res.OtherCountries[ip] = cc
				mu.Unlock()
			})
		}
		if res.Err == nil {
			res.Country = r.geo.Country(ctx, res.IP, httpTimeout)
		}
		lookups.Wait()
	})
	if c.CheckIPv6 {
		wg.Go(func() {
			// One answer is enough here: the point is to see whether IPv6 goes around the VPN.
			v6, err6 := netwatch.PublicIP(ctx, c.IPv6Services, httpTimeout, true)
			if err6 == nil {
				res.IP6 = v6.IP
				res.Country6 = r.geo.Country(ctx, v6.IP, httpTimeout)
			}
		})
	}
	if c.RouteCheck {
		if urls := procs.RouteURLs(procs.Targets(c)); len(urls) > 0 {
			wg.Go(func() {
				res.Routes = map[string]guard.Route{}
				for u, rt := range netwatch.Routes(ctx, urls, httpTimeout) {
					if rt.Country == "" { // loc=XX or Tor: ask the geo services like for any IP
						rt.Country = r.geo.Country(ctx, rt.IP, httpTimeout)
					}
					res.Routes[u] = guard.Route{IP: rt.IP, Country: rt.Country}
				}
			})
		}
	}
	wg.Go(func() {
		res.NetID = netwatch.NetworkID()
		if c.DNSCheck != "off" {
			dnsCtx, cancel := context.WithTimeout(ctx, httpTimeout)
			res.DNS = netwatch.DNSResolver(dnsCtx)
			cancel()
			if res.DNS != "" {
				res.DNSCountry = r.geo.Country(ctx, res.DNS, httpTimeout)
			}
		}
	})
	wg.Wait()
	return res
}

// CheckHapp requests a probe without blocking the panel or starting another worker.
func (r *Runner) CheckHapp() {
	select {
	case r.happRequests <- struct{}{}:
	default:
	}
}

// watchHapp keeps checking the configured endpoint after Happ restarts.
func (r *Runner) watchHapp() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var previous string
	var next time.Time
	for {
		var now time.Time
		manual := false
		select {
		case <-r.ctx.Done():
			return
		case <-r.happRequests:
			now, manual = time.Now(), true
		case now = <-ticker.C:
		}
		value := r.G.HappProxy()
		if value == "" || !manual && value == previous && now.Before(next) {
			previous = value
			continue
		}
		previous, next = value, now.Add(10*time.Second)
		proxy, err := config.ParseHappProxy(value)
		if err != nil {
			continue
		}
		r.G.StartHappProbe(now, value)
		started := time.Now()
		result, err := r.probeHapp(r.ctx, proxy, httpTimeout)
		if r.ctx.Err() != nil {
			return
		}
		var ips []string
		if err == nil {
			ips = append([]string{result.IP}, result.Others...)
		}
		select {
		case r.happResults <- happObservation{proxy: value, ips: ips, elapsed: time.Since(started)}:
		case <-r.ctx.Done():
			return
		}
	}
}
