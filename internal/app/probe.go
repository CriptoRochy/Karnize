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
	proxy string
	ips   []string
}

func (r *Runner) probe(c *config.Config) {
	go func() {
		res := r.collectProbe(c)
		select {
		case r.results <- res:
		case <-r.ctx.Done():
		}
	}()
}

func (r *Runner) collectProbe(c *config.Config) guard.ProbeResult {
	var res guard.ProbeResult
	var wg sync.WaitGroup
	wg.Go(func() {
		var v4 netwatch.IPResult
		v4, res.Err = netwatch.PublicIP(r.ctx, c.IPServices, httpTimeout, false)
		res.IP, res.Votes, res.Others, res.Responses = v4.IP, v4.Votes, v4.Others, v4.Responses
		res.OtherCountries = make(map[string]string, len(v4.Others))
		var mu sync.Mutex
		var lookups sync.WaitGroup
		for _, ip := range v4.Others {
			lookups.Go(func() {
				cc := r.geo.Country(r.ctx, ip, httpTimeout)
				mu.Lock()
				res.OtherCountries[ip] = cc
				mu.Unlock()
			})
		}
		if res.Err == nil {
			res.Country = r.geo.Country(r.ctx, res.IP, httpTimeout)
		}
		lookups.Wait()
	})
	if c.CheckIPv6 {
		wg.Go(func() {
			// One answer is enough here: the point is to see whether IPv6 goes around the VPN.
			v6, err6 := netwatch.PublicIP(r.ctx, c.IPv6Services, httpTimeout, true)
			if err6 == nil {
				res.IP6 = v6.IP
				res.Country6 = r.geo.Country(r.ctx, v6.IP, httpTimeout)
			}
		})
	}
	if c.RouteCheck {
		if urls := procs.RouteURLs(procs.Targets(c)); len(urls) > 0 {
			wg.Go(func() {
				res.Routes = map[string]guard.Route{}
				for u, rt := range netwatch.Routes(r.ctx, urls, httpTimeout) {
					if rt.Country == "" { // loc=XX or Tor: ask the geo services like for any IP
						rt.Country = r.geo.Country(r.ctx, rt.IP, httpTimeout)
					}
					res.Routes[u] = guard.Route{IP: rt.IP, Country: rt.Country}
				}
			})
		}
	}
	wg.Go(func() {
		res.NetID = netwatch.NetworkID()
		if c.DNSCheck != "off" {
			ctx, cancel := context.WithTimeout(r.ctx, httpTimeout)
			res.DNS = netwatch.DNSResolver(ctx)
			cancel()
			if res.DNS != "" {
				res.DNSCountry = r.geo.Country(r.ctx, res.DNS, httpTimeout)
			}
		}
	})
	wg.Wait()
	return res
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
