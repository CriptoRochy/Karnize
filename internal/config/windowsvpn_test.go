package config

import "testing"

func TestWindowsVPNSettings(t *testing.T) {
	c := Default()
	c.WindowsVPNProfile = "Учёба VPN"
	c.WindowsVPNStart, c.WindowsVPNAllUsers = true, true
	c.WindowsVPNPoll = 15
	got, err := Parse([]byte(Render(c)))
	if err != nil || got.WindowsVPNProfile != c.WindowsVPNProfile || !got.WindowsVPNStart || !got.WindowsVPNAllUsers || got.WindowsVPNPoll != 15 {
		t.Fatalf("round trip: %v, %v", got, err)
	}
	for _, bad := range []string{"windows_vpn_poll: 4", "windows_vpn_poll: 601", "windows_vpn_profile: /disconnect"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
