package common

import "testing"

func TestIsCommonUsesLanguageAndPackageBoundaries(t *testing.T) {
	tests := []struct {
		language, packagePath string
		want                  bool
	}{
		{"go", "github.com/gin-gonic/gin", true},
		{"go", "github.com/gin-gonic/gin/render", true},
		{"go", "github.com/gin-gonic/ginkgo", false},
		{"python", "requests", true},
		{"python", "requestslib", false},
		{"javascript", "lodash/fp", true},
		{"rust", "serde_json", true},
		{"java", "com.fasterxml.jackson.databind", true},
	}
	for _, test := range tests {
		if got := IsCommon(test.language, test.packagePath); got != test.want {
			t.Errorf("IsCommon(%q, %q) = %v, want %v", test.language, test.packagePath, got, test.want)
		}
	}
}
