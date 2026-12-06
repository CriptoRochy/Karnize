package netwatch

import (
	"net/netip"
	"slices"
	"strings"
)

// IPv4 and IPv6 labels survive localization and the Windows OEM code page.
// Track stable IPv4 addresses and IPv6 availability, ignoring rotating IPv6 addresses.
func ipconfigState(output string) string {
	var addresses []string
	for _, line := range strings.Split(output, "\n") {
		label, value, ok := strings.Cut(line, ":")
		if !ok || (!strings.Contains(label, "IPv4") && !strings.Contains(label, "IPv6")) {
			continue
		}
		value, _, _ = strings.Cut(value, "(")
		ip, err := netip.ParseAddr(strings.TrimSpace(value))
		if err != nil || !ip.IsGlobalUnicast() {
			continue
		}
		if ip.Is6() {
			addresses = append(addresses, "ipv6")
		} else {
			addresses = append(addresses, ip.String())
		}
	}
	slices.Sort(addresses)
	return strings.Join(slices.Compact(addresses), ",")
}
