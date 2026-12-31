package callshape

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const (
	goAnyType            = "any"
	goEmptyInterfaceType = "interface{}"
)

// Evaluate excludes proven argument contradictions while retaining unknown conversions.
func Evaluate(language string, expected, actual []string) basetypes.EvidenceVerdict {
	// Python source annotations do not constrain runtime values. Catalog signatures
	// apply their finite builtin contracts through signatureArguments instead.
	if language == basetypes.LanguagePython {
		return basetypes.EvidenceUnknown
	}
	if len(expected) == 0 || len(actual) == 0 {
		return basetypes.EvidenceUnknown
	}
	if len(expected) != len(actual) {
		if language == basetypes.LanguageJava {
			return basetypes.EvidenceUnknown
		}
		return basetypes.EvidenceConflict
	}
	complete := true
	for i, wanted := range expected {
		wanted, got := strings.TrimSpace(wanted), strings.TrimSpace(actual[i])
		if wanted == "" || got == "" || language == basetypes.LanguageJava && got == "null" {
			complete = false
			continue
		}
		if language == basetypes.LanguageJava {
			if wanted == got {
				continue
			}
			if strings.HasSuffix(wanted, "[]") && !strings.Contains(got, "[") && !strings.ContainsAny(got, "<>?") {
				return basetypes.EvidenceConflict
			}
			complete = false
			continue
		}
		if language == basetypes.LanguageGo && (wanted == goAnyType || strings.ReplaceAll(wanted, " ", "") == goEmptyInterfaceType) {
			continue
		}
		if normalize(wanted) == normalize(got) {
			continue
		}
		if strings.HasPrefix(wanted, "io.") {
			complete = false
			continue
		}
		return basetypes.EvidenceConflict
	}
	if complete {
		return basetypes.EvidenceMatch
	}
	return basetypes.EvidenceUnknown
}

// normalize removes the established Go representation differences.
func normalize(value string) string {
	value = strings.TrimPrefix(strings.TrimSpace(value), "*")
	switch value {
	case "uint8":
		return "byte"
	case "int32":
		return "rune"
	default:
		return value
	}
}
