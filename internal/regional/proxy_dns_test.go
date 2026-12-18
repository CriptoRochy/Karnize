package regional

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type proxyDNSTransport func(*http.Request) (*http.Response, error)

func (f proxyDNSTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestProxyDNSQueryChecksResponseAndAddressFamily(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		wantIP     string
	}{
		{name: "valid", body: `{"Status":0,"Answer":[{"Type":5,"data":"alias.test."},{"Type":1,"data":"9.9.9.9"}]}`, wantIP: "9.9.9.9"},
		{name: "wrong family", body: `{"Status":0,"Answer":[{"Type":1,"data":"2001:4860::1"}]}`},
		{name: "truncated", body: `{"Status":0,"TC":true,"Answer":[{"Type":1,"data":"9.9.9.9"}]}`},
		{name: "missing status", body: `{"Answer":[{"Type":1,"data":"9.9.9.9"}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: proxyDNSTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Scheme != "https" || req.URL.Host != "cloudflare-dns.com" ||
					req.URL.Query().Get("name") != "example.test" || req.URL.Query().Get("type") != "A" {
					t.Fatalf("unexpected DNS request: %s", req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tt.body)), Header: make(http.Header)}, nil
			})}
			got, err := queryProxyDNS(context.Background(), client, "example.test", "A")
			if tt.wantIP == "" {
				if err == nil {
					t.Fatalf("accepted invalid answer: %v", got)
				}
			} else if err != nil || len(got) != 1 || got[0].String() != tt.wantIP {
				t.Fatalf("answer = %v, %v", got, err)
			}
		})
	}
}
