package kotlin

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
		{name: "stdlib", path: "kotlin.collections.List", want: basetypes.SourceStd},
		{name: "java_stdlib", path: "java.util.List", want: basetypes.SourceStd},
		{name: "workspace_relative", path: ".local.Foo", want: basetypes.SourceLocal},
		{name: "unknown", path: "com.example.Foo", want: basetypes.SourceImport},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kotlinImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
