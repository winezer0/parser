package cpp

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
		{name: "quoted", path: "\"local.h\"", want: basetypes.ModuleLocalProject},
		{name: "system", path: "<vector>", want: basetypes.ModuleStandardLibrary},
		{name: "catalog dependency", path: "<cpr/cpr.h>", want: basetypes.ModuleDependency},
		{name: "quoted catalog remains local", path: "\"cpr/cpr.h\"", want: basetypes.ModuleLocalProject},
		{name: "similar header is not catalogued", path: "<local/cpr.h>", want: basetypes.ModuleStandardLibrary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cppIncludeSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
