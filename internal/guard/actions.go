package guard

import (
	"slices"
	"strings"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/procs"
)

// apply swaps in an edited config and re-checks everything against it.
func (g *Guard) apply(now time.Time, c *config.Config, save bool) {
	if resumed := g.setConfig(c); len(resumed) > 0 {
		g.emit(now, Event{Kind: EvResumed, IP: g.ip, Country: g.country, Apps: procs.AppNames(resumed), Notify: true})
	}
	g.releaseUntargeted()
	if save {
		g.save()
	}
	g.reevaluateAll(now)
	g.stopProbe()
	g.nextCheck = now
	g.enforce(now)
}

// SetConfig applies an edited config.yaml.
func (g *Guard) SetConfig(now time.Time, c *config.Config) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	g.apply(now, c, false)
}

// Update changes the config from the menu or the panel and saves it.
func (g *Guard) Update(now time.Time, fn func(*config.Config)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	c := g.cfg.Clone()
	fn(c)
	g.apply(now, c, true)
}

func (g *Guard) AllowCurrentIP(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.ip == "" {
		return false
	}
	c := g.cfg.Clone()
	added := c.Allow.AddIP(g.ip)
	if g.ip6 != "" && c.Allow.AddIP(g.ip6) {
		added = true
	}
	// With split routing the protected services see another address: allow it too.
	for _, rt := range g.routeIPs() {
		if c.Allow.AddIP(rt.IP) {
			added = true
		}
	}
	if !added {
		return false
	}
	g.emit(now, Event{Kind: EvAllowedIP, IP: g.ip, Country: g.country})
	g.apply(now, c, true)
	return true
}

func (g *Guard) AllowCurrentCountry(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.country == "" {
		return false
	}
	c := g.cfg.Clone()
	added := c.Allow.AddCountry(g.country)
	if g.ip6 != "" && c.Allow.AddCountry(g.cc6) {
		added = true
	}
	for _, rt := range g.routeIPs() {
		if rt.Country != "" && c.Allow.AddCountry(rt.Country) {
			added = true
		}
	}
	if !added {
		return false
	}
	g.emit(now, Event{Kind: EvAllowedCountry, IP: g.ip, Country: g.country})
	g.apply(now, c, true)
	return true
}

// TrustCurrentNetwork marks the local network Karnize is on as trusted.
func (g *Guard) TrustCurrentNetwork(now time.Time, name string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.netID == "" || g.trusted() {
		return false
	}
	if name = strings.TrimSpace(name); name == "" {
		name = g.netID
	}
	c := g.cfg.Clone()
	c.TrustedNetworks = append(c.TrustedNetworks, config.TrustedNetwork{Name: name, ID: g.netID})
	g.emit(now, Event{Kind: EvTrusted, Network: name})
	g.apply(now, c, true)
	return true
}

// ToggleApp turns a built-in preset on or off.
func (g *Guard) ToggleApp(now time.Time, id string) {
	g.Update(now, func(c *config.Config) {
		if i := slices.Index(c.Apps, id); i >= 0 {
			c.Apps = slices.Delete(c.Apps, i, i+1)
		} else {
			c.Apps = append(c.Apps, id)
		}
	})
}

// Pause stops protecting for d (Forever = until restart).
func (g *Guard) Pause(now time.Time, d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if d == Forever {
		g.pausedUntil = now.AddDate(100, 0, 0)
	} else {
		g.pausedUntil = now.Add(d)
	}
	for _, gr := range g.groups {
		gr.status, gr.reason = OK, NoReason
		g.resume(gr)
		gr.closing = map[int]time.Time{}
	}
	g.emit(now, Event{Kind: EvPaused, Dur: d})
}

func (g *Guard) Unpause(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.pausedUntil.IsZero() {
		return
	}
	g.pausedUntil = time.Time{}
	g.emit(now, Event{Kind: EvUnpaused})
	g.nextCheck = now
	g.reevaluateAll(now)
}

// CheckNow re-checks the IP on the next step.
func (g *Guard) CheckNow(now time.Time) {
	g.mu.Lock()
	g.nextCheck = now
	g.mu.Unlock()
}
