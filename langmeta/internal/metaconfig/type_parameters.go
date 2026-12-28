package metaconfig

import (
	"fmt"
	"unicode"
)

// validateTypeParameters rejects duplicate and malformed declaration variable names.
func validateTypeParameters(parameters []string, context string) error {
	seen := make(map[string]bool, len(parameters))
	for _, name := range parameters {
		if name == "" || seen[name] {
			return fmt.Errorf("%s has invalid generic parameter %q", context, name)
		}
		for index, r := range name {
			if r != '_' && r != '$' && !unicode.IsLetter(r) && !(index > 0 && unicode.IsDigit(r)) {
				return fmt.Errorf("%s has invalid generic parameter %q", context, name)
			}
		}
		seen[name] = true
	}
	return nil
}
