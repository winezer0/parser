package basetypes

import (
	"strconv"
	"strings"
)

// callArgumentSyntax decodes a single unambiguous positional fact across JSON persistence.
func callArgumentSyntax(stored any, position int) (string, bool) {
	if position <= 0 {
		return "", false
	}
	var entries []string
	switch values := stored.(type) {
	case []string:
		entries = values
	case []any:
		for _, value := range values {
			entry, ok := value.(string)
			if !ok {
				return "", false
			}
			entries = append(entries, entry)
		}
	default:
		return "", false
	}
	prefix := strconv.Itoa(position) + ":"
	var result string
	for _, entry := range entries {
		if !strings.HasPrefix(entry, prefix) {
			continue
		}
		value := strings.TrimPrefix(entry, prefix)
		if result != "" || value == "" {
			return "", false
		}
		result = value
	}
	return result, result != ""
}
