package netwatch

import (
	"net/http"
	"net/url"
	"os/exec"
)

func SystemProxy() *url.URL {
	out, err := exec.Command("/usr/sbin/scutil", "--proxy").Output()
	if err != nil {
		return nil
	}
	return parseScutil(string(out))
}

func proxySelector() func(*http.Request) (*url.URL, error) { return http.ProxyURL(SystemProxy()) }
