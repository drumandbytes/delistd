// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
)

// matchesAllowedDomain reports whether rawURL's host is an allowed domain or a
// subdomain of one. Shared by ValidateDomain and NavigateAndFill.
func matchesAllowedDomain(rawURL string, allowedDomains []string) (bool, string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false, "", fmt.Errorf("invalid URL: %w", err)
	}

	// Hostname drops the port and the brackets of an IPv6 literal; a trailing
	// dot names the same host
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")

	for _, d := range allowedDomains {
		d = strings.ToLower(d)
		if d == "" {
			continue
		}
		if host == d || strings.HasSuffix(host, "."+d) {
			return true, d, nil
		}
	}
	return false, host, nil
}

func containsAny(text string, phrases []string) bool {
	return slices.ContainsFunc(phrases, func(p string) bool { return strings.Contains(text, p) })
}

// nonPublicPrefixes are ranges IsGlobalUnicast accepts that still aren't the
// public internet: carrier-grade NAT, benchmarking, and NAT64 (which maps to
// any IPv4 address, private ones included).
var nonPublicPrefixes = []*net.IPNet{
	mustCIDR("100.64.0.0/10"),
	mustCIDR("198.18.0.0/15"),
	mustCIDR("64:ff9b::/96"),
}

func mustCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

// publicIP reports whether ip is a public unicast address.
func publicIP(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	return !slices.ContainsFunc(nonPublicPrefixes, func(n *net.IPNet) bool { return n.Contains(ip) })
}
