package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportSourceClassification(t *testing.T) {
	tests := []struct {
		name string
		path string
		want basetypes.ModuleClass
	}{
		{name: "relative", path: "./user", want: basetypes.ModuleLocalProject},
		{name: "third_party", path: "react", want: basetypes.ModuleDependency},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := jsImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
