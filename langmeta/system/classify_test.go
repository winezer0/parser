package system

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestClassifySelectsOneSystemLayer(t *testing.T) {
	tests := []struct {
		language, packagePath, symbol string
		want                          basetypes.SystemLayer
	}{
		{basetypes.LanguageGo, "", "len", basetypes.SystemLayerBuiltin},
		{basetypes.LanguageGo, "fmt", "Println", basetypes.SystemLayerStdlib},
		{basetypes.LanguagePython, "requests", "get", basetypes.SystemLayerCommon},
		{basetypes.LanguageGo, "example.com/app", "Run", basetypes.SystemLayerNone},
	}
	for _, test := range tests {
		if got := Classify(test.language, test.packagePath, test.symbol); got != test.want {
			t.Errorf("Classify(%q, %q, %q) = %q, want %q", test.language, test.packagePath, test.symbol, got, test.want)
		}
	}
}
