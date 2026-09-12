package system

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestClassifyPackageSelectsOneSystemLayer(t *testing.T) {
	tests := []struct {
		language, packagePath string
		want                  basetypes.SystemLayer
	}{
		{basetypes.LanguageGo, "", basetypes.SystemLayerNone},
		{basetypes.LanguageGo, "fmt", basetypes.SystemLayerStdlib},
		{basetypes.LanguagePython, "requests", basetypes.SystemLayerCommon},
		{basetypes.LanguageGo, "example.com/app", basetypes.SystemLayerNone},
	}
	for _, test := range tests {
		if got := ClassifyPackage(test.language, test.packagePath); got != test.want {
			t.Errorf("ClassifyPackage(%q, %q) = %q, want %q", test.language, test.packagePath, got, test.want)
		}
	}
}
