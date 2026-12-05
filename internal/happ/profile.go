// Package happ implements interoperability with Happ Desktop routing profiles.
package happ

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

const ProfilePrefix = "happ://routing/add/"

type DomainRules struct {
	Proxy  string `json:"proxy"`
	Direct string `json:"direct"`
	Block  string `json:"block"`
}

var domainLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// ProfileLink builds an importable Happ profile. Unmatched domains use the proxy.
func (rules DomainRules) ProfileLink() (string, error) {
	profile := map[string]any{
		"Name": "Karnize", "GlobalProxy": "true", "RemoteDNSType": "DoH", "DomesticDNSType": "DoH",
		"RemoteDNSDomain": "", "RemoteDNSIP": "", "DomesticDNSDomain": "", "DomesticDNSIP": "",
		"Geoipurl": "", "Geositeurl": "", "LastUpdated": "", "DnsHosts": []any{},
		"DirectIp": []string{}, "ProxyIp": []string{}, "BlockIp": []string{},
		"DomainStrategy": "IPIfNonMatch", "FakeDNS": "false",
	}
	var previous []domainRule
	for _, list := range []struct{ field, entries string }{
		{"ProxySites", rules.Proxy}, {"DirectSites", rules.Direct}, {"BlockSites", rules.Block},
	} {
		patterns := []string{}
		for entry := range strings.SplitSeq(list.entries, "\n") {
			entry = strings.ToLower(strings.TrimSpace(entry))
			if entry == "" {
				continue
			}
			rule := domainRule{entry: entry, list: list.field}
			rule.base, rule.wildcard = strings.CutPrefix(entry, "*.")
			if !validDomain(rule.base) {
				return "", fmt.Errorf("invalid domain rule %q", entry)
			}
			for _, prior := range previous {
				if prior.list != rule.list && prior.overlaps(rule) {
					return "", fmt.Errorf("conflicting domain rules %q and %q", prior.entry, rule.entry)
				}
			}
			pattern := "full:" + rule.base
			if rule.wildcard {
				pattern = `regexp:^([^.]+\.)+` + regexp.QuoteMeta(rule.base) + "$"
			}
			if !slices.Contains(patterns, pattern) {
				patterns = append(patterns, pattern)
				previous = append(previous, rule)
			}
		}
		profile[list.field] = patterns
	}
	if len(previous) == 0 {
		return "", fmt.Errorf("at least one domain rule is required")
	}
	data, err := json.Marshal(profile)
	if err != nil {
		return "", err
	}
	return ProfilePrefix + base64.StdEncoding.EncodeToString(data), nil
}

type domainRule struct {
	entry, list, base string
	wildcard          bool
}

func (r domainRule) overlaps(other domainRule) bool {
	return r.base == other.base && r.wildcard == other.wildcard ||
		r.wildcard && strings.HasSuffix(other.base, "."+r.base) ||
		other.wildcard && strings.HasSuffix(r.base, "."+other.base)
}

func validDomain(name string) bool {
	if len(name) > 253 || !strings.Contains(name, ".") {
		return false
	}
	if _, err := netip.ParseAddr(name); err == nil {
		return false
	}
	for label := range strings.SplitSeq(name, ".") {
		if !domainLabel.MatchString(label) {
			return false
		}
	}
	return true
}
