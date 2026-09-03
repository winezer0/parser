package projectconfig

import (
	"strings"
	"testing"
)

func TestProjectConfigFiles(t *testing.T) {
	files := ConfigFiles()
	if len(files) == 0 {
		t.Error("ProjectConfigFiles() returned empty slice")
	}
	expected := map[string]bool{
		"go.mod":       false,
		"package.json": false,
		"Cargo.toml":   false,
	}
	for _, f := range files {
		if _, ok := expected[f]; ok {
			expected[f] = true
		}
	}
	for name, found := range expected {
		if !found {
			t.Errorf("ProjectConfigFiles() missing %q", name)
		}
	}
	// Verify no glob patterns are included.
	for _, f := range files {
		if strings.ContainsAny(f, "*?") {
			t.Errorf("ProjectConfigFiles() contains glob pattern %q — all entries must be exact filenames", f)
		}
	}
}
