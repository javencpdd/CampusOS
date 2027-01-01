// Package outbound handles fixed destinations configured by the operator.
// Requests cannot provide a different authority, path, proxy or redirect.
package outbound

import (
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

var ErrTarget = errors.New("invalid managed destination")

// Target accepts HTTPS or an explicit loopback IP for an on-host adapter.
// Query strings, fragments and user information cannot serve as credentials.
func Target(raw string) (string, error) {
	if len(raw) > 1024 || strings.ContainsAny(raw, "?#\\") || strings.Contains(raw, "%") {
		return "", ErrTarget
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Scheme == "" || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") ||
		u.RawPath != "" || u.String() != raw {
		return "", ErrTarget
	}
	for _, r := range raw {
		if r < 33 || r > 126 {
			return "", ErrTarget
		}
	}
	if p := u.Port(); p != "" {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || n == 0 {
			return "", ErrTarget
		}
	}
	if u.Scheme != "https" {
		ip, err := netip.ParseAddr(u.Hostname())
		if u.Scheme != "http" || err != nil || !ip.IsLoopback() {
			return "", ErrTarget
		}
	}
	return u.Scheme + "://" + u.Host, nil
}
