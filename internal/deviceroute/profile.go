// Package deviceroute builds the dual-stack Windows TUN policy.
package deviceroute

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"

	"golang.org/x/net/idna"
	"strings"
)

const tunName = "Karnize TUN"

type Settings struct {
	Physical     string   `json:"physical"`
	VPN          string   `json:"vpn_interface"`
	SOCKS        string   `json:"socks"`
	Core         string   `json:"proxy_executable"`
	Endpoint     string   `json:"endpoint_ip"`
	PeerPort     uint16   `json:"endpoint_port"`
	PeerProtocol uint8    `json:"endpoint_protocol"`
	DirectZones  []string `json:"direct_zones"`
}

type fields = map[string]any

const nativePort = 35971

func profile(s Settings, password string) ([]byte, error) {
	endpoint, err := netip.ParseAddr(s.Endpoint)
	if err != nil || !endpoint.IsGlobalUnicast() || endpoint.Zone() != "" || endpoint.Is4In6() {
		return nil, errors.New("endpoint_ip must be a unicast VPN server IP")
	}
	if strings.TrimSpace(s.Physical) == "" || strings.EqualFold(s.Physical, tunName) || strings.EqualFold(s.Physical, s.VPN) {
		return nil, errors.New("choose distinct physical, VPN and Karnize interfaces")
	}
	if (s.VPN == "") == (s.SOCKS == "") || strings.EqualFold(s.VPN, tunName) {
		return nil, errors.New("choose either vpn_interface or a local SOCKS5 listener")
	}
	ru, err := directZones(s.DirectZones)
	if err != nil {
		return nil, err
	}
	direct := fields{"type": "direct", "tag": "physical", "bind_interface": s.Physical, "domain_resolver": "ru-dns"}
	vpn := fields{"type": "socks", "tag": "vpn", "server": "127.0.0.1", "server_port": nativePort, "version": "5", "username": "karnize", "password": password}
	rules := []fields{}
	if s.SOCKS != "" {
		addr, err := netip.ParseAddrPort(s.SOCKS)
		if err != nil || !addr.Addr().IsLoopback() || addr.Port() == 0 || s.Core == "" {
			return nil, errors.New("socks requires a loopback IP:port and proxy_executable")
		}
		vpn = fields{"type": "socks", "tag": "vpn", "version": "5", "server": addr.Addr().String(), "server_port": addr.Port()}
		// The core may only establish the encrypted carrier to the pinned peer.
		rules = append(rules, fields{"process_path": s.Core, "ip_cidr": netip.PrefixFrom(endpoint, endpoint.BitLen()).String(), "outbound": "physical"}, fields{"process_path": s.Core, "action": "reject"})
	} else if s.Core != "" {
		return nil, errors.New("proxy_executable is only used with socks")
	}
	rules = append(rules, fields{"port": 53, "action": "hijack-dns"})
	dnsRules := []fields{{"query_type": []string{"A", "AAAA"}, "server": "names"}, {"query_type": []string{"HTTPS", "SVCB"}, "action": "predefined", "rcode": "NOERROR"}}
	if len(ru) > 0 {
		rules = append(rules, fields{"domain_suffix": ru, "outbound": "physical"})
		dnsRules = append(dnsRules, fields{"domain_suffix": ru, "server": "ru-dns"})
	}
	return json.MarshalIndent(fields{
		"log":          fields{"disabled": true},
		"experimental": fields{"cache_file": fields{"enabled": true, "store_fakeip": true}},
		"inbounds":     []fields{{"type": "tun", "tag": "device", "interface_name": tunName, "address": []string{"172.31.254.1/30", "fd8a:6b61:726e::1/126"}, "auto_route": true, "route_exclude_address": []string{netip.PrefixFrom(endpoint, endpoint.BitLen()).String()}, "strict_route": true, "stack": "mixed"}},
		"outbounds":    []fields{vpn, direct},
		"dns": fields{"servers": []fields{
			{"type": "fakeip", "tag": "names", "inet4_range": "198.18.0.0/15", "inet6_range": "fc00::/18"},
			{"type": "https", "tag": "ru-dns", "server": "1.1.1.1", "bind_interface": s.Physical},
			{"type": "https", "tag": "vpn-dns", "server": "1.1.1.1", "detour": "vpn"}},
			"rules": dnsRules, "final": "vpn-dns"},
		"route": fields{"rules": rules, "final": "vpn", "find_process": s.SOCKS != ""},
	}, "", "  ")
}

// A separate executable identity lets WFP restrict native VPN sockets even when
// Windows changes its route for an existing connection.
func nativeProfile(c Settings, password string) ([]byte, error) {
	return json.Marshal(fields{
		"log":       fields{"disabled": true},
		"inbounds":  []fields{{"type": "socks", "listen": "127.0.0.1", "listen_port": nativePort, "users": []fields{{"username": "karnize", "password": password}}}},
		"outbounds": []fields{{"type": "direct", "tag": "native", "bind_interface": c.VPN, "domain_resolver": "native-dns"}},
		"dns":       fields{"servers": []fields{{"type": "https", "tag": "native-dns", "server": "1.1.1.1", "bind_interface": c.VPN}}},
		"route":     fields{"final": "native"},
	})
}

func directZones(entries []string) ([]string, error) {
	if entries == nil {
		return []string{"ru", "xn--p1ai", "su", "ru.net"}, nil
	}
	if len(entries) > 512 {
		return nil, errors.New("at most 512 direct zones are supported")
	}
	var zones []string
	for _, entry := range entries {
		zone, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(entry), "."), "."))
		if _, ipErr := netip.ParseAddr(zone); err != nil || ipErr == nil || zone == "" || len(zone) > 253 {
			return nil, fmt.Errorf("invalid direct DNS zone %q", entry)
		}
		for label := range strings.SplitSeq(zone, ".") {
			if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return nil, fmt.Errorf("invalid direct DNS zone %q", entry)
			}
			for _, char := range label {
				if !(char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '-') {
					return nil, fmt.Errorf("invalid direct DNS zone %q", entry)
				}
			}
		}
		if !slices.Contains(zones, zone) {
			zones = append(zones, zone)
		}
	}
	return zones, nil
}
