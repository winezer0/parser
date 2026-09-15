package declare

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestAnnotationCapability(t *testing.T) {
	tests := []struct {
		name     string
		language string
		kind     basetypes.NodeKind
		role     basetypes.TypeCandidateRole
		want     TypeAnnotationCapability
		fallback bool
	}{
		{name: "javascript parameter", language: basetypes.LanguageJavaScript, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationUnsupported, fallback: true},
		{name: "typescript parameter", language: basetypes.LanguageTypeScript, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationAllowed, fallback: true},
		{name: "python parameter", language: basetypes.LanguagePython, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationAllowed, fallback: true},
		{name: "php parameter", language: basetypes.LanguagePHP, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationAllowed, fallback: true},
		{name: "ruby parameter", language: basetypes.LanguageRuby, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationUnsupported, fallback: true},
		{name: "kotlin local", language: basetypes.LanguageKotlin, kind: basetypes.KindLocal, role: basetypes.TypeCandidateReceiver, want: TypeAnnotationAllowed, fallback: true},
		{name: "kotlin parameter", language: basetypes.LanguageKotlin, kind: basetypes.KindParam, role: basetypes.TypeCandidateParameter, want: TypeAnnotationRequired},
		{name: "return remains conservative", language: basetypes.LanguageTypeScript, kind: basetypes.KindFunction, role: basetypes.TypeCandidateReturn},
		{name: "unknown language", language: basetypes.LanguageJava, kind: basetypes.KindLocal, role: basetypes.TypeCandidateValue},
		{name: "non-value node", language: basetypes.LanguageJavaScript, kind: basetypes.KindType, role: basetypes.TypeCandidateValue},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := AnnotationCapability(test.language, test.kind, test.role); got != test.want {
				t.Fatalf("AnnotationCapability() = %q, want %q", got, test.want)
			}
			if got := AllowsUnknownFallback(test.language, test.kind, test.role); got != test.fallback {
				t.Fatalf("AllowsUnknownFallback() = %v, want %v", got, test.fallback)
			}
		})
	}
}

func TestAllowsInferredReturnFallback(t *testing.T) {
	for _, language := range []string{basetypes.LanguageJavaScript, basetypes.LanguageTypeScript, basetypes.LanguagePython, basetypes.LanguagePHP, basetypes.LanguageKotlin} {
		if !AllowsInferredReturnFallback(language) {
			t.Fatalf("AllowsInferredReturnFallback(%q) = false", language)
		}
	}
	for _, language := range []string{basetypes.LanguageGo, basetypes.LanguageC, basetypes.LanguageCpp, basetypes.LanguageJava, basetypes.LanguageCSharp, basetypes.LanguageRust} {
		if AllowsInferredReturnFallback(language) {
			t.Fatalf("AllowsInferredReturnFallback(%q) = true", language)
		}
	}
}
