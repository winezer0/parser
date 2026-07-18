package php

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
		{name: "relative", path: "./vendor/autoload.php", want: basetypes.SourceLocal},
		{name: "absolute", path: "/app/Controller.php", want: basetypes.SourceLocal},
		{name: "unknown", path: "vendor/autoload.php", want: basetypes.SourceImport},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := phpIncludeSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
