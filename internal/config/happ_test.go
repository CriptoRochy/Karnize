package config

import "testing"

func TestHappProxyConfig(t *testing.T) {
	for _, raw := range []string{"", "socks5://127.0.0.1:10808", "http://[::1]:10809"} {
		c := Default()
		c.HappProxy = raw
		c.HappConnectOnStart = raw != ""
		parsed, err := Parse([]byte(Render(c)))
		if err != nil || parsed.HappProxy != raw || parsed.HappConnectOnStart != c.HappConnectOnStart {
			t.Fatalf("round trip for %q: %#v, %v", raw, parsed, err)
		}
	}
	for _, raw := range []string{
		"https://127.0.0.1:10808", "http://example.com:1080", "http://127.0.0.1",
		"socks5://127.0.0.1:0", "socks5://127.0.0.1:65536",
		"http://user:password@127.0.0.1:8080", "http://127.0.0.1:8080/?url=a",
	} {
		if _, err := ParseHappProxy(raw); err == nil {
			t.Errorf("accepted invalid endpoint %q", raw)
		}
	}
}

func TestHappDefaultForExistingConfigWithoutProxy(t *testing.T) {
	cfg, err := Parse([]byte("language: ru"))
	if err != nil || cfg.HappProxy != "socks5://127.0.0.1:10808" {
		t.Fatalf("missing proxy default: %+v, %v", cfg, err)
	}
}
