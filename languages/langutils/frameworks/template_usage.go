package frameworks

import (
	"strings"
	"unicode"
)

// isComponentTagName reports whether a template tag uses component naming conventions.
func isComponentTagName(raw string) bool {
	if raw == "" || strings.HasPrefix(raw, "svelte:") || strings.HasPrefix(raw, "astro:") {
		return false
	}
	return unicode.IsUpper(rune(raw[0])) || strings.Contains(raw, "-")
}

// ComponentRefName converts a template component tag to its Go-style reference name.
func ComponentRefName(raw string) string {
	if raw == "" {
		return ""
	}
	if unicode.IsUpper(rune(raw[0])) {
		return raw
	}
	var b strings.Builder
	for _, p := range strings.Split(raw, "-") {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}
