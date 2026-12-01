package validation

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ValidURL validates a stored HTTP(S) URL. It does not resolve its host.
func ValidURL(value string) bool {
	scheme, rest, ok := strings.Cut(value, "://")
	if !ok || (scheme != "http" && scheme != "https") {
		return false
	}
	if strings.ContainsAny(value, "<>\"{}|\\^`") || strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return false
	}

	authority, tail := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, tail = rest[:i], rest[i:]
	}
	path, _, _ := strings.Cut(tail, "?")
	path, _, _ = strings.Cut(path, "#")
	if strings.ContainsAny(path, "[]") || strings.Count(tail, "#") > 1 {
		return false
	}
	// url.Parse accepts malformed escapes in the raw query.
	if _, err := url.PathUnescape(tail); err != nil {
		return false
	}

	server := authorityPattern.FindStringSubmatch(authority)
	if server == nil {
		return false
	}
	if _, err := url.PathUnescape(server[1]); err != nil {
		return false
	}
	if server[3] != "" {
		if _, err := strconv.ParseUint(server[3], 10, 31); err != nil {
			return false
		}
	}
	host := server[2]
	if strings.HasPrefix(host, "[") {
		address, zone, scoped := strings.Cut(host[1:len(host)-1], "%")
		ip, err := netip.ParseAddr(address)
		return err == nil && ip.Is6() && (!scoped || zonePattern.MatchString(zone))
	}
	if !dnsPattern.MatchString(host) {
		return false
	}
	labels := strings.Split(strings.TrimSuffix(host, "."), ".")
	last := labels[len(labels)-1]
	if len(labels) == 1 || last[0] < '0' || last[0] > '9' {
		return true
	}

	// java.net.URI interprets a dotted host ending in a digit-led label as IPv4.
	if len(labels) != 4 || strings.HasSuffix(host, ".") {
		return false
	}
	for _, label := range labels {
		if _, err := strconv.ParseUint(label, 10, 8); err != nil {
			return false
		}
	}
	return true
}

var (
	authorityPattern = regexp.MustCompile(`^(?:([^@/\[\]]*)@)?(\[[0-9A-Za-z:._%]+\]|[0-9A-Za-z.-]+)(?::([0-9]*))?$`)
	dnsPattern       = regexp.MustCompile(`(?i)^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.?$`)
	zonePattern      = regexp.MustCompile(`^[a-zA-Z0-9._]+$`)
)
