package netwatch

import (
	"net/http"
	"time"
)

type environmentTransport struct {
	direct, proxied *http.Transport
}

func (t environmentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	proxy, err := http.ProxyFromEnvironment(req)
	if err != nil {
		return nil, err
	}
	if proxy == nil {
		return t.direct.RoundTrip(req)
	}
	return t.proxied.RoundTrip(req)
}

func client(timeout time.Duration, network string) *http.Client {
	return &http.Client{Timeout: timeout, Transport: environmentTransport{
		direct:  transport(timeout, network, nil),
		proxied: transport(timeout, "tcp", http.ProxyFromEnvironment),
	}}
}
