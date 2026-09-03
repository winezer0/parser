package thirdparty

import "testing"

func TestIsCommonPackageUsesLanguageAndPackageBoundaries(t *testing.T) {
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
		if got := IsCommonPackage(test.language, test.packagePath); got != test.want {
			t.Errorf("IsCommonPackage(%q, %q) = %v, want %v", test.language, test.packagePath, got, test.want)
		}
	}
}

func TestPackageRulesFingerprintIsStableAndNonEmpty(t *testing.T) {
	first := PackageRulesFingerprint()
	if first == "" || first == "unavailable" {
		t.Fatalf("PackageRulesFingerprint() = %q", first)
	}
	if first != PackageRulesFingerprint() {
		t.Fatal("package rules fingerprint changed between calls")
	}
}
