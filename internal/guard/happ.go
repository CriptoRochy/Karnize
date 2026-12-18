package guard

import (
	"errors"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
)

var ErrHappProxyChanged = errors.New("Happ proxy configuration changed; reopen setup")

// HappState is an observation of traffic sent through the configured local proxy.
type HappState struct {
	Checked    bool       `json:"checked"`
	CheckedAt  *time.Time `json:"checkedAt,omitempty"`
	Checking   bool       `json:"checking,omitempty"`
	DurationMS int64      `json:"durationMs,omitempty"`
	IPs        []string   `json:"ips,omitempty"`
}

func (g *Guard) HappProxy() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cfg.HappProxy
}

func (g *Guard) StartHappProbe(now time.Time, proxy string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if proxy != "" && proxy == g.cfg.HappProxy {
		g.happ.Checking = true
		g.publish(now)
	}
}

func (g *Guard) HandleHappProbe(now time.Time, proxy string, ips []string, elapsed ...time.Duration) {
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
	if len(elapsed) > 0 {
		g.happ.DurationMS = elapsed[0].Milliseconds()
	}
	g.publish(now)
}

// SaveHappProxy commits the new proxy only if the configuration tested in the
// setup dialog is still current and the updated configuration can be saved.
func (g *Guard) SaveHappProxy(now time.Time, previous, endpoint string) error {
	proxy, err := config.ParseHappProxy(endpoint)
	if err != nil {
		return err
	}
	if proxy == nil {
		return errors.New("enter a Happ proxy address")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cfg.HappProxy != previous {
		return ErrHappProxyChanged
	}
	if g.cfg.HappProxy == proxy.String() {
		return nil
	}
	next := g.cfg.Clone()
	next.HappProxy = proxy.String()
	if g.d.SaveConfig != nil {
		if err := g.d.SaveConfig(next.Clone()); err != nil {
			return err
		}
	}
	g.cfg = next
	g.happ = HappState{}
	g.publish(now)
	return nil
}
