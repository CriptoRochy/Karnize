package netwatch

import (
	"context"
	"net/http"
	"net/netip"
	"net/url"
	"time"
)

var happIPServices = []string{
	"https://api64.ipify.org",
	"https://ipinfo.io/ip",
}

// HappIP checks the egress visible through Happ Desktop's configured local proxy.
// The transport always uses that proxy, including when a system proxy is set.
func HappIP(ctx context.Context, proxy *url.URL, timeout time.Duration) (IPResult, error) {
	return happIP(ctx, happClient(proxy, timeout), happIPServices)
}

func happIP(ctx context.Context, client *http.Client, services []string) (IPResult, error) {
	return publicIP(ctx, client, services, func(ip netip.Addr) bool {
		return ip.IsGlobalUnicast() && !ip.IsPrivate() && ip.Zone() == ""
	})
}

func happClient(proxy *url.URL, timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: transport(timeout, "tcp", http.ProxyURL(proxy)),
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
