package config

import (
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// ParseHappProxy validates the local proxy URL used for monitoring Happ Desktop.
func ParseHappProxy(value string) (*url.URL, error) {
	if value = strings.TrimSpace(value); value == "" {
		return nil, nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "socks5" && u.Scheme != "http") ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(value, "#") {
		return nil, errors.New("happ_proxy: use a local proxy URL such as socks5://127.0.0.1:10808 or http://127.0.0.1:10809")
	}
	host, hostErr := netip.ParseAddr(u.Hostname())
	port, portErr := strconv.ParseUint(u.Port(), 10, 16)
	if hostErr != nil || !host.IsLoopback() || host.Zone() != "" || portErr != nil || port == 0 {
		return nil, errors.New("happ_proxy: a loopback IP and a port between 1 and 65535 are required")
	}
	return u, nil
}
