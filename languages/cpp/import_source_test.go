package cpp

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
		{name: "quoted", path: "\"local.h\"", want: basetypes.SourceLocal},
		{name: "system", path: "<vector>", want: basetypes.SourceStd},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cppIncludeSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}
