package c_lang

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
		{name: "quoted", path: "quoted", want: basetypes.SourceLocal},
		{name: "system", path: "system", want: basetypes.SourceStd},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cIncludeSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
