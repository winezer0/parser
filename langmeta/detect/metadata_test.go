package detect

import (
	"reflect"
	"testing"
)

func TestNormalizeLanguage(t *testing.T) {
	tests := []struct {
		name     string
		language string
		want     string
	}{
		{name: "canonical", language: "python", want: "python"},
		{name: "case and spaces", language: " GoLang ", want: "go"},
		{name: "javascript alias", language: "js", want: "javascript"},
		{name: "typescript alias", language: "TS", want: "typescript"},
		{name: "csharp alias", language: "C#", want: "csharp"},
		{name: "unknown", language: "Custom", want: "custom"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NormalizeLanguage(test.language); got != test.want {
				t.Fatalf("NormalizeLanguage(%q) = %q, want %q", test.language, got, test.want)
			}
		})
	}
}

func TestExtensions(t *testing.T) {
	tests := []struct {
		name     string
		language string
		contains []string
	}{
		{name: "go alias", language: "golang", contains: []string{".go", ".mod"}},
		{name: "typescript alias", language: "ts", contains: []string{".cts", ".mts", ".ts", ".tsx"}},
		{name: "php", language: "php", contains: []string{".php", ".php7", ".phtml"}},
		{name: "shared cpp header", language: "cpp", contains: []string{".cpp", ".h", ".hpp"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Extensions(test.language)
			for _, extension := range test.contains {
				if !containsExtension(got, extension) {
					t.Fatalf("Extensions(%q) = %#v, missing %q", test.language, got, extension)
				}
			}
		})
	}
	all := Extensions("")
	if len(all) <= len(Extensions("go")) {
		t.Fatalf("Extensions(empty) = %#v", all)
	}
	if !reflect.DeepEqual(all, Extensions("")) {
		t.Fatal("Extensions(empty) is not deterministic")
	}
}

func TestMatchesLanguage(t *testing.T) {
	tests := []struct {
		name     string
		detected string
		allowed  []string
		want     bool
	}{
		{name: "empty allows all", detected: "go", want: true},
		{name: "alias match", detected: "typescript", allowed: []string{"ts"}, want: true},
		{name: "case match", detected: "CSharp", allowed: []string{"cs"}, want: true},
		{name: "mismatch", detected: "go", allowed: []string{"java"}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := MatchesLanguage(test.detected, test.allowed); got != test.want {
				t.Fatalf("MatchesLanguage() = %t, want %t", got, test.want)
			}
		})
	}
}

func containsExtension(extensions []string, target string) bool {
	for _, extension := range extensions {
		if extension == target {
			return true
		}
	}
	return false
}
