package netwatch

import (
	"net/http"
	"net/url"

	"golang.org/x/sys/windows/registry"
)

func SystemProxy() *url.URL {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	enabled, _, _ := k.GetIntegerValue("ProxyEnable")
	server, _, _ := k.GetStringValue("ProxyServer")
	return parseWinProxy(enabled == 1, server)
}

func proxySelector() func(*http.Request) (*url.URL, error) { return http.ProxyURL(SystemProxy()) }
