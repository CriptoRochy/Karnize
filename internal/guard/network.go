package guard

import (
	"slices"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
)

func (g *Guard) trusted() bool {
	_, ok := g.cfg.Trusted(g.netID)
	return ok
}

// dnsLeak: the resolver is in another country than the VPN exit, and that country isn't allowed either.
func (g *Guard) dnsLeak(a config.Allow) bool {
	return g.dnsCC != "" && g.country != "" && g.dnsCC != g.country && !slices.Contains(a.Countries, g.dnsCC)
}

// HandleProbe takes the result of an IP check started by StartProbe.
func (g *Guard) HandleProbe(now time.Time, r ProbeResult) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.probing || r.ID != g.probeID {
		return
	}
	defer g.publish(now)
	g.stopProbe()

	sameNetwork := r.NetID == g.netID
	if !sameNetwork {
		g.netID = r.NetID
		if n, ok := g.cfg.Trusted(r.NetID); ok {
			g.emit(now, Event{Kind: EvTrusted, Network: n.Name})
		}
	}

	g.serviceIPs = r.ServiceIPs
	g.responses = r.Responses
	g.otherCountries = r.OtherCountries
	g.ip6, g.cc6 = r.IP6, r.Country6
	g.dns, g.dnsCC, g.routes = r.DNS, r.DNSCountry, r.Routes
	if r.Err != nil {
		g.handleOffline(now, sameNetwork && g.ip != "" && !g.offline)
		return
	}

	if g.offline {
		g.emit(now, Event{Kind: EvOnline, IP: r.IP, Country: r.Country})
	} else if g.ip != "" && r.IP != g.ip {
		g.emit(now, Event{Kind: EvIPChanged, IP: r.IP, Country: r.Country})
	}
	g.offline, g.ip, g.country = false, r.IP, r.Country
	g.votes, g.others = r.Votes, r.Others

	g.allowFirstNetwork(now)

	if g.cfg.DNSCheck == "warn" && !g.trusted() && g.dnsLeak(g.cfg.Allow) {
		if k := g.netID + "|" + g.dnsCC; k != g.dnsWarned {
			g.dnsWarned = k
			g.emit(now, Event{Kind: EvDNSLeak, IP: g.dns, Country: g.dnsCC, Notify: true})
		}
	}
	g.reevaluateAll(now)
}

func (g *Guard) handleOffline(now time.Time, retryAllowed bool) {
	if !g.offline {
		g.emit(now, Event{Kind: EvOffline})
	}
	g.offline, g.ip, g.country, g.votes, g.others = true, "", "", 0, nil
	g.nextCheck = now.Add(FastCheck)
	if g.paused(now) {
		return
	}
	for _, gr := range g.groups {
		if _, _, known := g.assessRoutes(gr, g.allowFor(gr)); known {
			g.reevaluate(now, gr)
			continue
		}
		// A group that was already allowed on this network can wait for one
		// fast retry. A second failure has no previous IP and freezes as usual.
		if retryAllowed && gr.status == OK && !(g.cfg.CheckIPv6 && g.ip6 != "" && !g.allowFor(gr).Matches(g.ip6, g.cc6)) {
			continue
		}
		switch {
		case g.cfg.BlockWhenOffline && (gr.status == OK || gr.status == Starting):
			g.toSuspect(now, gr, Offline)
		case !g.cfg.BlockWhenOffline && (gr.status == Starting || gr.reason == NetChanged || gr.reason == Offline):
			g.toOK(now, gr)
		case g.cfg.BlockWhenOffline && gr.status == Suspect:
			gr.reason = Offline
		}
	}
}

func (g *Guard) allowFirstNetwork(now time.Time) {
	if !g.autoAllow {
		return
	}
	if !g.cfg.Allow.IsEmpty() {
		g.autoAllow = false
		return
	}

	// With split routing the protected services may see a different IP than the generic probes.
	ip, country := g.ip, g.country
	if routes := g.routeIPs(); len(routes) > 0 {
		for _, route := range routes {
			g.cfg.Allow.AddIP(route.IP)
		}
		ip, country = routes[0].IP, routes[0].Country
	} else {
		if g.votes < g.cfg.Need() || len(g.others) != 0 {
			return // wait for a confirmed initial address before persisting it
		}
		g.cfg.Allow.AddIP(g.ip)
	}
	if g.ip6 != "" {
		g.cfg.Allow.AddIP(g.ip6)
	}
	g.autoAllow = false
	g.save()
	g.emit(now, Event{Kind: EvAutoAllowed, IP: ip, Country: country, Notify: true})
}

// routeIPs lists the distinct routes the protected services reported, in target order.
func (g *Guard) routeIPs() []Route {
	var out []Route
	seen := map[string]bool{}
	for _, gr := range g.groups {
		for _, t := range gr.tgts {
			for _, u := range t.Routes {
				if rt, ok := g.routes[u]; ok && !seen[rt.IP] {
					seen[rt.IP] = true
					out = append(out, rt)
				}
			}
		}
	}
	return out
}

// assessRoutes returns the route that explains the verdict. One disallowed
// response rejects the group, while allowing it requires a complete response.
func (g *Guard) assessRoutes(gr *group, a config.Allow) (Route, Reason, bool) {
	if !g.cfg.RouteCheck || len(gr.tgts) == 0 {
		return Route{}, NoReason, false
	}
	var first Route
	complete := true
	for _, t := range gr.tgts {
		if len(t.Routes) == 0 {
			complete = false
		}
		for _, u := range t.Routes {
			route, observed := g.routes[u]
			if !observed {
				complete = false
				continue
			}
			if !a.Matches(route.IP, route.Country) {
				return route, IPNotAllowed, true
			}
			if first.IP == "" {
				first = route
			}
		}
	}
	return first, NoReason, complete
}

// verdict says why the network is not trusted for a group, or NoReason if it is.
func (g *Guard) verdict(gr *group) Reason {
	if g.trusted() {
		return NoReason
	}
	a := g.allowFor(gr)
	if _, why, ok := g.assessRoutes(gr, a); ok {
		if why != NoReason {
			return why
		}
		// The services themselves see an allowed address: the IP services may
		// disagree among themselves (split routing), that's not this group's traffic.
	} else {
		if !a.Matches(g.ip, g.country) {
			if g.country == "" && len(a.Countries) > 0 {
				return Unconfirmed
			}
			return IPNotAllowed
		}
		// Every independently observed exit must satisfy this group's policy.
		if len(g.others) > 0 && len(a.Countries) == 0 {
			return Unconfirmed
		}
		for _, ip := range g.others {
			if !a.Matches(ip, g.otherCountries[ip]) {
				return Unconfirmed
			}
		}
		if max(g.votes, g.responses) < g.cfg.Need() {
			return Unconfirmed
		}
	}
	if g.cfg.CheckIPv6 && g.ip6 != "" && !a.Matches(g.ip6, g.cc6) {
		return IPv6Leak
	}
	if g.cfg.DNSCheck == "block" && g.dnsLeak(a) {
		return DNSLeak
	}
	return NoReason
}

func (g *Guard) reevaluateAll(now time.Time) {
	if g.offline || g.ip == "" {
		return
	}
	allOK := true
	for _, gr := range g.groups {
		g.reevaluate(now, gr)
		if gr.status != OK {
			allOK = false
		}
	}
	if allOK {
		g.nextCheck = now.Add(g.cfg.CheckInterval.D())
	} else {
		g.nextCheck = now.Add(FastCheck)
	}
}

func (g *Guard) reevaluate(now time.Time, gr *group) {
	if g.paused(now) {
		gr.status, gr.reason = OK, NoReason
		return
	}
	why := g.verdict(gr)
	if why == NoReason {
		g.toOK(now, gr)
		return
	}
	switch gr.status {
	case OK, Starting:
		g.toSuspect(now, gr, why)
	case Suspect:
		if gr.reason != why {
			gr.reason = why
			g.announceFrozen(now, gr)
		}
	case Blocked:
		gr.reason = why
	}
}

// addrFor is the address to tell about for a group: what its services see when the
// route decides (the one that isn't allowed, if any), else what the IP services see.
func (g *Guard) addrFor(gr *group) (ip, cc string) {
	if route, _, known := g.assessRoutes(gr, g.allowFor(gr)); known {
		return route.IP, route.Country
	}
	return g.ip, g.country
}
