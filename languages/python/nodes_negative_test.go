package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonNegative_CommentNotExtracted verifies that code inside Python comments is not extracted.
func TestPythonNegative_CommentNotExtracted(t *testing.T) {
	src := []byte(`# def hidden_func(): pass
# class Secret:
#     def secret_method(self): pass

def real_func():
    """
    def docstring_fake(): pass
    """
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Functions and classes inside comments should not be extracted.
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hidden_func" {
			t.Fatal("function 'hidden_func' from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "Secret" {
			t.Fatal("class 'Secret' from comment should NOT be extracted")
		}
		// Functions inside docstrings should not be extracted.
		if n.Kind == basetypes.KindFunction && n.Name == "docstring_fake" {
			t.Fatal("function 'docstring_fake' from docstring should NOT be extracted")
		}
	}

	// Positive check: real_func should exist.
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "real_func" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected function 'real_func' to be extracted")
	}
}

// TestPythonNegative_StringLiteralNotExtracted verifies that code inside Python string literals is not extracted.
func TestPythonNegative_StringLiteralNotExtracted(t *testing.T) {
	src := []byte(`def real():
	x = """
	class FakeClass:
		def fake_method(self):
			pass
	"""
	return x
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Name == "FakeClass" || n.Name == "fake_method" {
			t.Fatalf("%q from string literal should NOT be extracted", n.Name)
		}
	}
}
