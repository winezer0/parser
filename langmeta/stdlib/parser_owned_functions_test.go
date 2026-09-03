package stdlib

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestIsParserOwnedFunction(t *testing.T) {
	tests := []struct {
		name     string
		language string
		symbol   string
		want     bool
	}{
		{name: "c printf", language: basetypes.LanguageC, symbol: "printf", want: true},
		{name: "java println", language: basetypes.LanguageJava, symbol: "println", want: true},
		{name: "rust println", language: basetypes.LanguageRust, symbol: "println", want: true},
		{name: "go len is intrinsic", language: basetypes.LanguageGo, symbol: "len", want: false},
		{name: "unknown symbol", language: basetypes.LanguageJava, symbol: "unknown", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsParserOwnedFunction(test.language, test.symbol); got != test.want {
				t.Fatalf("IsParserOwnedFunction(%q, %q) = %v, want %v", test.language, test.symbol, got, test.want)
			}
		})
	}
}
