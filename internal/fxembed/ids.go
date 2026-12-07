package fxembed

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	statusIDRe  = regexp.MustCompile(`^\d{2,20}$`)
	statusURLRe = regexp.MustCompile(`/status(?:es)?/(\d{2,20})(?:[/?#]|$)`)
	handleRe    = regexp.MustCompile(`^(?:(?i:id):\d{1,20}|[A-Za-z0-9_]{1,15})$`)
)

// StatusID accepts a numeric post ID or any x.com/twitter.com-style post URL.
func StatusID(s string) (string, error) {
	s = strings.TrimSpace(s)
	if statusIDRe.MatchString(s) {
		return s, nil
	}
	if m := statusURLRe.FindStringSubmatch(s); m != nil {
		return m[1], nil
	}
	return "", fmt.Errorf("invalid post id or url: %q", s)
}

// Handle accepts "@user", "user", "id:123" or a profile URL.
func Handle(s string) (string, error) {
	s = strings.TrimSpace(s)
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		s = strings.SplitN(strings.Trim(u.Path, "/"), "/", 2)[0]
	}
	s = strings.TrimPrefix(s, "@")
	if !handleRe.MatchString(s) {
		return "", fmt.Errorf("invalid handle: %q", s)
	}
	return s, nil
}
