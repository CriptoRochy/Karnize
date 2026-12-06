package happ

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestProfileLink(t *testing.T) {
	link, err := (DomainRules{Proxy: "EXAMPLE.COM\n*.docs.example.com\nexample.com", Direct: "docs.example.com", Block: "*.bad.test"}).ProfileLink()
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(link, ProfilePrefix)
	if !ok {
		t.Fatal("missing Happ scheme")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		GlobalProxy string
		ProxySites  []string
		DirectSites []string
		BlockSites  []string
	}
	if err := json.Unmarshal(data, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.GlobalProxy != "true" || !slices.Equal(profile.DirectSites, []string{"full:docs.example.com"}) ||
		len(profile.ProxySites) != 2 || profile.ProxySites[0] != "full:example.com" || len(profile.BlockSites) != 1 {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	mask := regexp.MustCompile(strings.TrimPrefix(profile.ProxySites[1], "regexp:"))
	if mask.MatchString("docs.example.com") || !mask.MatchString("v2.api.docs.example.com") || mask.MatchString("docs.example.com.invalid") {
		t.Fatalf("incorrect wildcard match: %s", mask)
	}
}

func TestProfileRejectsInvalidAndConflictingRules(t *testing.T) {
	for _, rules := range []DomainRules{
		{}, {Proxy: "https://example.com/"}, {Block: "192.0.2.1"},
		{Proxy: "*.example.com", Direct: "api.example.com"},
		{Direct: "*.example.com", Block: "*.api.example.com"},
		{Direct: "example.com", Block: "EXAMPLE.COM"},
	} {
		if _, err := rules.ProfileLink(); err == nil {
			t.Errorf("unexpectedly accepted %+v", rules)
		}
	}
}

func TestProfileNormalizesZoneAndIDN(t *testing.T) {
	link, err := (DomainRules{Direct: ".РФ\n.xn--p1ai\n.ru", Proxy: "example.ru.com"}).ProfileLink()
	if err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(link, ProfilePrefix))
	if err != nil {
		t.Fatal(err)
	}
	var profile struct{ DirectSites []string }
	if err := json.Unmarshal(data, &profile); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(profile.DirectSites, []string{"domain:xn--p1ai", "domain:ru"}) {
		t.Fatalf("unexpected zone rules: %v", profile.DirectSites)
	}
	if _, err := (DomainRules{Direct: ".рф", Proxy: "пример.xn--p1ai"}).ProfileLink(); err == nil {
		t.Fatal("accepted conflicting IDN rules")
	}
}
