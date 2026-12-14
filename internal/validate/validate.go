// Package validate validates user-supplied URLs.
package validate

import (
	"fmt"
	"net/url"
	"strings"
)

// MaxURLLength is the maximum accepted URL length in bytes.
const MaxURLLength = 2048

// URL reports whether s is a valid http or https URL.
func URL(s string) error {
	if s == "" {
		return fmt.Errorf("url: must not be empty")
	}
	if len(s) > MaxURLLength {
		return fmt.Errorf("url: exceeds maximum length of %d bytes", MaxURLLength)
	}
	u, err := url.Parse(s)
	if err != nil {
		return fmt.Errorf("url: malformed: %w", err)
	}
	if u.Scheme == "" {
		return fmt.Errorf("url: scheme is required")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("url: scheme must be http or https, got %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("url: host is required")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("url: host is required")
	}
	if strings.ContainsAny(host, " ") {
		return fmt.Errorf("url: host contains invalid characters")
	}
	return nil
}

// Alias validates a custom alias: 3-64 chars, letters/digits/dash/underscore.
func Alias(s string) error {
	if len(s) < 3 {
		return fmt.Errorf("alias: must be at least 3 characters")
	}
	if len(s) > 64 {
		return fmt.Errorf("alias: must be at most 64 characters")
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return fmt.Errorf("alias: contains invalid character %q", r)
	}
	return nil
}
