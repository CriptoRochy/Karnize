package deviceroute

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestDeviceProfiles(t *testing.T) {
	for _, c := range []Settings{
		{Physical: "Wi-Fi", VPN: "Work VPN", Endpoint: "203.0.113.7"},
		{Physical: "Wi-Fi", SOCKS: "127.0.0.1:10808", Core: `C:\v2ray\xray.exe`, Endpoint: "2001:db8::7"},
	} {
		b, err := profile(c, "test")
		if err != nil {
			t.Fatal(err)
		}
		var p struct {
			Route struct {
				Final string
				Rules []struct {
					Outbound     string
					DomainSuffix []string `json:"domain_suffix"`
				}
			}
			Outbounds []struct {
				Tag, Type string
				Bind      string `json:"bind_interface"`
			}
		}
		if err := json.Unmarshal(b, &p); err != nil {
			t.Fatal(err)
		}
		if p.Route.Final != "vpn" || p.Outbounds[0].Tag != "vpn" || p.Outbounds[0].Type != "socks" || p.Outbounds[1].Bind != c.Physical {
			t.Fatal("unbound egress")
		}
		last := p.Route.Rules[len(p.Route.Rules)-1]
		if last.Outbound != "physical" || len(last.DomainSuffix) != 4 {
			t.Fatal("missing domain policy")
		}
		if path := os.Getenv("KARNIZE_TEST_SING_BOX"); path != "" {
			configs := [][]byte{b}
			if c.VPN != "" {
				native, err := nativeProfile(c, "test")
				if err != nil {
					t.Fatal(err)
				}
				configs = append(configs, native)
			}
			for _, config := range configs {
				cmd := exec.Command(path, "check", "-c", "stdin")
				cmd.Stdin = bytes.NewReader(config)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
			}
		}
	}
}
func TestRejectUnsafeBindings(t *testing.T) {
	for _, c := range []Settings{
		{Physical: "Wi-Fi", VPN: "wi-fi", Endpoint: "1.2.3.4"},
		{Physical: "Wi-Fi", SOCKS: "10.0.0.1:1080", Core: "xray", Endpoint: "1.2.3.4"},
		{Physical: "Wi-Fi", VPN: "Work", SOCKS: "127.0.0.1:1080", Endpoint: "1.2.3.4"},
		{Physical: "Wi-Fi", VPN: "Work", Endpoint: "vpn.example.org"},
	} {
		if _, err := profile(c, "test"); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}

func TestDirectZoneValidation(t *testing.T) {
	zones, err := directZones([]string{".РФ", ".xn--p1ai", ".com.ru."})
	if err != nil || len(zones) != 2 || zones[0] != "xn--p1ai" || zones[1] != "com.ru" {
		t.Fatalf("%v: %v", zones, err)
	}
	for _, invalid := range []string{"127.0.0.1", "https://example.ru", "*.ru", ".", "malformed..ru", "_internal.ru"} {
		if zones, err := directZones([]string{invalid}); err == nil {
			t.Errorf("accepted %q: %v", invalid, zones)
		}
	}
}
