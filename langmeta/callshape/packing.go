package callshape

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// packedSignatureArguments matches declared variadic arrays against syntax-proven invocation modes.
// Unknown declaration conventions and incomplete argument evidence cannot reject a signature.
func packedSignatureArguments(language string, parameters []string, call Call) basetypes.EvidenceVerdict {
	if len(parameters) == 0 || len(call.ArgumentTypes) == 0 || len(call.ArgumentTypes) < len(parameters)-1 {
		return basetypes.EvidenceUnknown
	}
	last := len(parameters) - 1
	array := parameters[last]
	var element string
	if language == basetypes.LanguageGo && strings.HasPrefix(array, "[]") {
		element = strings.TrimPrefix(array, "[]")
	} else if language == basetypes.LanguageJava && strings.HasSuffix(array, "[]") {
		element = strings.TrimSuffix(array, "[]")
	} else {
		return basetypes.EvidenceUnknown
	}
	expected := make([]string, len(call.ArgumentTypes))
	for index := range expected {
		if index < last {
			expected[index] = parameters[index]
		} else {
			expected[index] = element
		}
	}
	if language == basetypes.LanguageGo && call.Expanded {
		if len(expected) != len(parameters) {
			return basetypes.EvidenceUnknown
		}
		expected[last] = array
	}
	individual := Evaluate(language, expected, call.ArgumentTypes)
	if language != basetypes.LanguageJava || len(expected) != len(parameters) {
		return individual
	}
	// Java accepts both a final array and individual varargs; conversions and
	// subtyping remain unknown unless either invocation mode is proven exact.
	expected[last] = array
	packed := Evaluate(language, expected, call.ArgumentTypes)
	if individual == basetypes.EvidenceMatch || packed == basetypes.EvidenceMatch {
		return basetypes.EvidenceMatch
	}
	if individual == basetypes.EvidenceConflict && packed == basetypes.EvidenceConflict {
		return basetypes.EvidenceConflict
	}
	return basetypes.EvidenceUnknown
}
