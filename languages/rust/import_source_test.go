package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportSourceClassification(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "crate", path: "crate::mod::Thing", want: basetypes.SourceLocal},
		{name: "std", path: "std::io", want: basetypes.SourceStd},
		{name: "unknown", path: "serde::Deserialize", want: basetypes.SourceImport},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rustImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
