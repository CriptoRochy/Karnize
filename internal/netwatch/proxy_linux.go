package netwatch

import (
	"net/http"
	"net/url"
)

// On Linux there is no single system proxy; the usual environment variables are honoured.
func proxySelector() func(*http.Request) (*url.URL, error) { return http.ProxyFromEnvironment }
