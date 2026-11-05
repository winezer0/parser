package valueflow

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
)

// DecimalIndex canonicalizes a proven decimal index token, retaining unknown on invalid input.
// Language adapters own token-kind selection and language-specific digit separators.
func DecimalIndex(token string) basetypes.ValueKey {
	return IntegerIndex(token, 10)
}

// IntegerIndex canonicalizes a proven integer token using the adapter-selected numeric base.
// Base zero follows explicit prefixes and leading-zero octal; invalid syntax remains unknown.
func IntegerIndex(token string, base int) basetypes.ValueKey {
	index, err := strconv.ParseInt(token, base, 64)
	if err != nil {
		return basetypes.ValueKey{}
	}
	return basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.FormatInt(index, 10)}
}
