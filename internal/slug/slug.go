// Package slug generates and validates URL slugs.
package slug

import "strings"

// Slugify converts a title into a lowercase, hyphen-separated slug using only
// ASCII letters, digits, and hyphens. Other characters are dropped.
func Slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	pendingDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			pendingDash = false
		case r == ' ' || r == '-' || r == '_' || r == '.' || r == '/' || r == '\t':
			pendingDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// Valid reports whether s is a safe slug: non-empty, at most 200 chars, using
// only a-z, 0-9, and hyphens, with no leading or trailing hyphen.
func Valid(s string) bool {
	if s == "" || len(s) > 200 || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

// Reserved reports whether s collides with a texd route prefix.
func Reserved(s string) bool {
	switch s {
	case "cms", "api", "category", "categories", "tag", "assets", "feed", "feed.xml", "about", "healthz":
		return true
	}
	return false
}
