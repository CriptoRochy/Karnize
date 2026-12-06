package netwatch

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
	"sync"
	"time"
)

var ErrOffline = errors.New("no public IP probe returned a usable address")

var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

func publicAddress(ip netip.Addr) bool {
	return ip.Zone() == "" && ip.IsGlobalUnicast() && !ip.IsPrivate() && !carrierGradeNAT.Contains(ip)
}

// transport uses fresh connections for each request: no keep-alive, because a reused
// connection stays on the old route and reports the old IP after the VPN switches;
// the system proxy read right now; one address family, so IPv4 and IPv6 are
// checked separately (a VPN that tunnels only IPv4 leaks the real IPv6).
func transport(timeout time.Duration, network string, proxy func(*http.Request) (*url.URL, error)) *http.Transport {
	d := &net.Dialer{Timeout: timeout}
	return &http.Transport{
		Proxy:               proxy,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: timeout,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, network, addr)
		},
	}
}

func getText(ctx context.Context, c *http.Client, u string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "curl/8.7.1") // services answer plain text to curl
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errors.New(resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	return strings.TrimSpace(string(b)), err
}

// IPResult is what the IP services said.
type IPResult struct {
	ServiceIPs map[string]string // responding URL to observed exit IP
	Responses  int               // distinct service URLs that supplied a valid address
	IP         string            // the address most services agree on
	Votes      int               // how many services returned it
	Others     []string          // different addresses other services returned: a sign of a leak or a lying service
}

// Confirmed reports whether at least need services agree and none disagrees.
func (r IPResult) Confirmed(need int) bool { return r.Votes >= need && len(r.Others) == 0 }

// PublicIP asks each distinct service at once and collects all replies within timeout.
// v6 selects IPv6; with no IPv6 connectivity it returns ErrOffline quickly.
func PublicIP(ctx context.Context, services []string, timeout time.Duration, v6 bool) (IPResult, error) {
	network := "tcp4"
	if v6 {
		network = "tcp6"
	}
	return publicIP(ctx, client(timeout, network), services, func(a netip.Addr) bool {
		return a.Is4() != v6
	})
}

func publicIP(ctx context.Context, c *http.Client, services []string, accept func(netip.Addr) bool) (IPResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	type answer struct{ service, ip string }
	answers := make(chan answer, len(services))
	var wg sync.WaitGroup
	seen := make(map[string]bool, len(services))
	for _, s := range services {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			t, err := getText(ctx, c, u)
			a, perr := netip.ParseAddr(t)
			a = a.Unmap()
			if err != nil || perr != nil || !publicAddress(a) || !accept(a) {
				return
			}
			answers <- answer{u, a.String()}
		}(s)
	}
	go func() { wg.Wait(); close(answers) }()

	votes := map[string]int{}
	serviceIPs := map[string]string{}
	for a := range answers {
		votes[a.ip]++
		serviceIPs[a.service] = a.ip
	}
	result, err := tally(votes)
	result.ServiceIPs = serviceIPs
	return result, err
}

func tally(votes map[string]int) (IPResult, error) {
	var r IPResult
	for ip, n := range votes {
		r.Responses += n
		if n > r.Votes || (n == r.Votes && ip < r.IP) {
			r.IP, r.Votes = ip, n
		}
	}
	if r.IP == "" {
		return r, ErrOffline
	}
	for ip := range votes {
		if ip != r.IP {
			r.Others = append(r.Others, ip)
		}
	}
	sort.Strings(r.Others)
	return r, nil
}

// Geo looks up and caches the country of an IP.
type Geo struct {
	mu    sync.Mutex
	cache map[string]string
}

func NewGeo() *Geo { return &Geo{cache: map[string]string{}} }

var geoServices = []string{"https://ipinfo.io/%s/country", "https://ipapi.co/%s/country/", "https://api.country.is/%s"}

func (g *Geo) Country(ctx context.Context, ip string, timeout time.Duration) string {
	g.mu.Lock()
	cc, ok := g.cache[ip]
	g.mu.Unlock()
	if ok {
		return cc
	}
	// The IP is in the URL, so the lookup may go over any route.
	c := client(timeout, "tcp")
	for _, f := range geoServices {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		t, err := getText(ctx, c, strings.Replace(f, "%s", ip, 1))
		cancel()
		if err != nil {
			continue
		}
		if strings.HasPrefix(t, "{") { // country.is answers {"ip":"..","country":"NL"}
			var result struct{ Country string }
			if json.Unmarshal([]byte(t), &result) != nil {
				continue
			}
			t = result.Country
		}
		if len(t) == 2 && isLetters(t) {
			cc = strings.ToUpper(t)
			g.mu.Lock()
			g.cache[ip] = cc
			g.mu.Unlock()
			return cc
		}
	}
	return ""
}

func isLetters(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// HTTPClient is a plain client through the system proxy, for update checks and downloads.
func HTTPClient(timeout time.Duration) *http.Client {
	return client(timeout, "tcp")
}
