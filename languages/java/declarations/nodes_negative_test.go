package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaNegative_CommentNotExtracted verifies that code in Java comments is not extracted
func TestJavaNegative_CommentNotExtracted(t *testing.T) {
	src := []byte(`class App {
	// public void hidden() { System.out.println("invisible"); }
	// public static class InnerClass { int x; }
	public void visible() {}
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Methods/classes in comments should not be extracted
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "hidden" {
			t.Fatal("method 'hidden' from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "InnerClass" {
			t.Fatal("class 'InnerClass' from comment should NOT be extracted")
		}
	}

	// Positive verification: visible should exist
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "visible" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected method 'visible' to be extracted")
	}
}

// TestJavaNegative_StringLiteralNotExtracted verifies that code in Java string literals is not extracted
func TestJavaNegative_StringLiteralNotExtracted(t *testing.T) {
	src := []byte(`class App {
	void run() {
		String code = "class Fake { void fakeMethod() {} }";
		System.out.println(code);
	}
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Name == "Fake" || n.Name == "fakeMethod" {
			t.Fatalf("%q from string literal should NOT be extracted", n.Name)
		}
	}
}
