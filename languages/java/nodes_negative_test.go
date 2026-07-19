package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaNegative_CommentNotExtracted 验证 Java 注释中的代码不会被提取
func TestJavaNegative_CommentNotExtracted(t *testing.T) {
	src := []byte(`class App {
	// public void hidden() { System.out.println("invisible"); }
	// public static class InnerClass { int x; }
	public void visible() {}
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 注释中的方法/类不应被提取
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "hidden" {
			t.Fatal("method 'hidden' from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "InnerClass" {
			t.Fatal("class 'InnerClass' from comment should NOT be extracted")
		}
	}

	// 正向验证：visible 应存在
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

// TestJavaNegative_StringLiteralNotExtracted 验证 Java 字符串中的代码不会被提取
func TestJavaNegative_StringLiteralNotExtracted(t *testing.T) {
	src := []byte(`class App {
	void run() {
		String code = "class Fake { void fakeMethod() {} }";
		System.out.println(code);
	}
}
`)
	extractor := NewJavaExtractor()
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
