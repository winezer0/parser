package java

import (
	"testing"
)

// TestLanguage tests language name
func TestLanguage(t *testing.T) {
	extractor := NewJavaExtractor()
	if extractor.Language() != "java" {
		t.Errorf("expected language 'java', got %s", extractor.Language())
	}
}

// TestExtensions tests file extensions
func TestExtensions(t *testing.T) {
	extractor := NewJavaExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".java" {
		t.Errorf("expected extensions ['.java'], got %v", exts)
	}
}
