package declare

import "github.com/winezer0/parser/basetypes"

// TypeAnnotationCapability describes whether one language slot accepts explicit type syntax.
type TypeAnnotationCapability string

const (
	TypeAnnotationAllowed     TypeAnnotationCapability = "allowed"
	TypeAnnotationRequired    TypeAnnotationCapability = "required"
	TypeAnnotationUnsupported TypeAnnotationCapability = "unsupported"
)

// AnnotationCapability returns the parser-owned annotation rule for a language slot.
func AnnotationCapability(language string, kind basetypes.NodeKind, role basetypes.TypeCandidateRole) TypeAnnotationCapability {
	if !isValueTypeSlot(kind, role) {
		return ""
	}
	switch language {
	case basetypes.LanguageJavaScript, basetypes.LanguageRuby:
		return TypeAnnotationUnsupported
	case basetypes.LanguageTypeScript, basetypes.LanguagePython, basetypes.LanguagePHP:
		return TypeAnnotationAllowed
	case basetypes.LanguageKotlin:
		if kind == basetypes.KindParam {
			return TypeAnnotationRequired
		}
		return TypeAnnotationAllowed
	default:
		return ""
	}
}

// AllowsUnknownFallback reports whether an empty non-return slot may yield a query-only unknown candidate.
func AllowsUnknownFallback(language string, kind basetypes.NodeKind, role basetypes.TypeCandidateRole) bool {
	capability := AnnotationCapability(language, kind, role)
	return capability == TypeAnnotationAllowed || capability == TypeAnnotationUnsupported
}

// AllowsInferredReturnFallback reports whether proven value-return flow may yield an unknown return candidate.
func AllowsInferredReturnFallback(language string) bool {
	switch language {
	case basetypes.LanguageJavaScript, basetypes.LanguageTypeScript, basetypes.LanguagePython, basetypes.LanguagePHP, basetypes.LanguageKotlin:
		return true
	default:
		return false
	}
}

func isValueTypeSlot(kind basetypes.NodeKind, role basetypes.TypeCandidateRole) bool {
	if role == basetypes.TypeCandidateReturn {
		return false
	}
	switch kind {
	case basetypes.KindParam, basetypes.KindField, basetypes.KindLocal, basetypes.KindVariable, basetypes.KindConstant:
		return true
	default:
		return false
	}
}
