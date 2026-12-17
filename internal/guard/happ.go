package guard

import "time"

// HappState is an observation of traffic sent through the configured local proxy.
type HappState struct {
	Checked   bool       `json:"checked"`
	CheckedAt *time.Time `json:"checkedAt,omitempty"`
	IPs       []string   `json:"ips,omitempty"`
}

func (g *Guard) HappProxy() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cfg.HappProxy
}

func (g *Guard) HandleHappProbe(now time.Time, proxy string, ips []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if proxy == "" || proxy != g.cfg.HappProxy {
		return
	}
	wasReachable := len(g.happ.IPs) != 0
	reachable := len(ips) != 0
	if !g.happ.Checked || reachable != wasReachable {
		if reachable {
			g.emit(now, Event{Kind: EvHappReachable, IP: ips[0]})
		} else {
			g.emit(now, Event{Kind: EvHappUnavailable})
		}
	}
	g.happ = HappState{Checked: true, CheckedAt: &now, IPs: ips}
	g.publish(now)
}
