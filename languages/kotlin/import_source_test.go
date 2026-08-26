package kotlin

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
		{name: "stdlib", path: "kotlin.collections.List", want: basetypes.ModuleStandardLibrary},
		{name: "java_stdlib", path: "java.util.List", want: basetypes.ModuleStandardLibrary},
		{name: "workspace_relative", path: ".local.Foo", want: basetypes.ModuleLocalProject},
		{name: "unknown", path: "com.example.Foo", want: basetypes.ModuleUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kotlinImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
