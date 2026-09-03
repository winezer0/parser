package builtin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestIsLanguageIntrinsic(t *testing.T) {
	tests := []struct {
		name     string
		language string
		symbol   string
		want     bool
	}{
		{name: "go len", language: basetypes.LanguageGo, symbol: "len", want: true},
		{name: "python list", language: basetypes.LanguagePython, symbol: "list", want: true},
		{name: "php shell exec", language: basetypes.LanguagePHP, symbol: "shell_exec", want: true},
		{name: "java println", language: basetypes.LanguageJava, symbol: "println", want: false},
		{name: "unknown symbol", language: basetypes.LanguageGo, symbol: "Printf", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsLanguageIntrinsic(test.language, test.symbol); got != test.want {
				t.Fatalf("IsLanguageIntrinsic(%q, %q) = %v, want %v", test.language, test.symbol, got, test.want)
			}
		})
	}
}
