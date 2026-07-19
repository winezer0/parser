package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonNegative_CommentNotExtracted 验证 Python 注释中的代码不会被提取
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

	// 注释中的 function/class 不应被提取
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hidden_func" {
			t.Fatal("function 'hidden_func' from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "Secret" {
			t.Fatal("class 'Secret' from comment should NOT be extracted")
		}
		// docstring 中的 function 不应被提取
		if n.Kind == basetypes.KindFunction && n.Name == "docstring_fake" {
			t.Fatal("function 'docstring_fake' from docstring should NOT be extracted")
		}
	}

	// 正向验证：real_func 应存在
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

// TestPythonNegative_StringLiteralNotExtracted 验证 Python 字符串中的代码不会被提取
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
