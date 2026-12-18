package netwatch

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"time"
)

var (
	happIPv4Services = []string{"https://api.ipify.org", "https://ipv4.icanhazip.com"}
	happIPv6Services = []string{"https://api6.ipify.org", "https://ipv6.icanhazip.com"}
	ErrHappSources   = errors.New("happ_ip_sources_unavailable")
	ErrHappMismatch  = errors.New("happ_ip_mismatch")
	ErrHappFamily    = errors.New("happ_ip_family_mismatch")
)

// HappIP checks the egress visible through Happ Desktop's configured local proxy.
// The transport always uses that proxy, including when a system proxy is set.
func HappIP(ctx context.Context, proxy *url.URL, timeout time.Duration) (IPResult, error) {
	client := happClient(proxy, timeout)
	type outcome struct {
		result IPResult
		err    error
	}
	ipv6 := make(chan outcome, 1)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		result, err := happFamilyIP(ctx, client, happIPv6Services, true)
		ipv6 <- outcome{result, err}
	}()
	result, err := happFamilyIP(ctx, client, happIPv4Services, false)
	if !errors.Is(err, ErrHappSources) {
		return result, err
	}
	fallback := <-ipv6
	return fallback.result, fallback.err
}

// HappIPForFamily checks the family of the already configured exit address.
func HappIPForFamily(ctx context.Context, proxy *url.URL, timeout time.Duration, ipv6 bool) (IPResult, error) {
	services := happIPv4Services
	if ipv6 {
		services = happIPv6Services
	}
	return happFamilyIP(ctx, happClient(proxy, timeout), services, ipv6)
}

func happFamilyIP(ctx context.Context, client *http.Client, services []string, ipv6 bool) (IPResult, error) {
	result, err := happIP(ctx, client, services)
	for _, value := range result.ServiceIPs {
		if ip, parseErr := netip.ParseAddr(value); parseErr == nil && ip.Is6() != ipv6 {
			return IPResult{}, ErrHappFamily
		}
	}
	if err != nil || result.Responses < 2 {
		return IPResult{}, ErrHappSources
	}
	if !result.Confirmed(2) {
		return IPResult{}, ErrHappMismatch
	}
	return result, nil
}

func happIP(ctx context.Context, client *http.Client, services []string) (IPResult, error) {
	return publicIP(ctx, client, services, func(netip.Addr) bool { return true })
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
