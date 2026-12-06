package guard

func (g *Guard) VPNSettings() (string, bool, bool, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cfg.WindowsVPNProfile, g.cfg.WindowsVPNAllUsers, g.cfg.WindowsVPNStart, g.cfg.WindowsVPNPoll
}

func (g *Guard) SetVPNStatus(profile string, allUsers bool, status string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if profile == g.cfg.WindowsVPNProfile && allUsers == g.cfg.WindowsVPNAllUsers {
		g.vpnStatus = status
	}
}
