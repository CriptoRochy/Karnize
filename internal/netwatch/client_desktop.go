//go:build darwin || windows

package netwatch

import (
	"net/http"
	"time"
)

func client(timeout time.Duration, network string) *http.Client {
	proxy := SystemProxy()
	if proxy != nil {
		network = "tcp"
	}
	return &http.Client{Timeout: timeout, Transport: transport(timeout, network, http.ProxyURL(proxy))}
}
