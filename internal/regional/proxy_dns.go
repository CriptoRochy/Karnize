package regional

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strings"

	"golang.org/x/net/idna"
)

type proxyDial func(context.Context, string, string) (net.Conn, error)

func proxyDNS(dial proxyDial) func(context.Context, string) ([]netip.Addr, error) {
	transport := &http.Transport{DialContext: dial, DisableKeepAlives: true}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return func(ctx context.Context, host string) ([]netip.Addr, error) {
		host, err := idna.Lookup.ToASCII(strings.TrimSuffix(host, "."))
		if err != nil || len(host) > 253 || !strings.Contains(host, ".") {
			return nil, errors.New("invalid or unqualified SOCKS5 destination hostname")
		}
		type answer struct {
			ips []netip.Addr
			err error
		}
		results := make(chan answer, 2)
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		for _, record := range []string{"A", "AAAA"} {
			go func() {
				ips, err := queryProxyDNS(ctx, client, host, record)
				results <- answer{ips, err}
			}()
		}
		var ips []netip.Addr
		for range 2 {
			result := <-results
			if result.err != nil {
				return nil, result.err
			}
			ips = append(ips, result.ips...)
		}
		if len(ips) == 0 {
			return nil, errors.New("proxied DNS returned no IP addresses")
		}
		sort.SliceStable(ips, func(i, j int) bool { return ips[i].Is4() && !ips[j].Is4() })
		return ips, nil
	}
}

func queryProxyDNS(ctx context.Context, client *http.Client, host, record string) ([]netip.Addr, error) {
	q := url.Values{"name": {host}, "type": {record}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://cloudflare-dns.com/dns-query?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("proxied DNS response failed")
	}
	var reply struct {
		Status *int
		TC     bool
		Answer []struct {
			Type int
			Data string
		}
	}
	decoder := json.NewDecoder(io.LimitReader(res.Body, 65536))
	if err := decoder.Decode(&reply); err != nil || reply.Status == nil || *reply.Status != 0 || reply.TC {
		return nil, errors.New("proxied DNS returned an invalid answer")
	}
	var addresses []netip.Addr
	for _, item := range reply.Answer {
		if (record != "A" || item.Type != 1) && (record != "AAAA" || item.Type != 28) {
			continue
		}
		ip, err := netip.ParseAddr(item.Data)
		if err != nil || ip.Zone() != "" || (record == "A" && !ip.Is4()) || (record == "AAAA" && !ip.Is6()) {
			return nil, errors.New("proxied DNS returned an invalid address")
		}
		addresses = append(addresses, ip.Unmap())
	}
	return addresses, nil
}
