package tsmgr

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRegisteredSourceOperations validates real grammar ranges across registered languages.
func TestRegisteredSourceOperations(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := registry.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, test := range []struct{ extension, source, expected, invalidPrefix string }{
		{".go", "package p\nfunc f() {\n var value = format(`hello\nworld`, request())\n sink(value)\n}\n", "value = format(`hello\nworld`, request())", ""},
		{".py", "def f():\n    value = format(\n        request()\n    )\n    sink(value)\n", "value = format(\n        request()\n    )", ""},
		{".js", "function f() {\n const value = format(\n request()\n );\n sink(value);\n}\n", "value = format(\n request()\n )", ""},
		{".ts", "function f() {\n const value = format(\n request()\n );\n sink(value);\n}\n", "value = format(\n request()\n )", ""},
		{".c", "void f(){\n int value = format(\n request()\n );\n sink(value);\n}\n", "value = format(\n request()\n )", ""},
		{".cpp", "void f(){\n int value = format(\n request()\n );\n sink(value);\n}\n", "value = format(\n request()\n )", ""},
		{".cs", "class A { void f(){\n var value = format(\n request()\n );\n sink(value);\n} }\n", "value = format(\n request()\n )", ""},
		{".java", "class A { void f(){\n String value = format(\n request()\n );\n sink(value);\n} }\n", "value = format(\n request()\n )", ""},
		{".kt", "fun f(){\n val value = format(\n request()\n )\n sink(value)\n}\n", "val value = format(\n request()\n )", ""},
		{".php", "<?php\nfunction f(){\n $value = format(\n request()\n );\n sink($value);\n}\n", "$value = format(\n request()\n )", "<?php "},
		{".rs", "fn f(){\n let value = format(\n request()\n );\n sink(value);\n}\n", "let value = format(\n request()\n );", ""},
	} {
		t.Run(test.extension, func(t *testing.T) {
			extractor, ok := registry.GetByExtension(test.extension)
			if !ok {
				t.Fatal("registered grammar unavailable")
			}
			port, ok := extractor.(interface {
				SourceOperationSpans(string, []byte) ([]basetypes.SourceOperationFact, error)
			})
			if !ok {
				t.Fatal("syntax capability unavailable")
			}
			facts, err := port.SourceOperationSpans("sample"+test.extension, []byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, fact := range facts {
				if fact.Text == test.expected && fact.StartLine > 1 && fact.EndLine > fact.StartLine {
					found = true
					if fact.Owner.Type == "" || fact.Owner.StartLine < 1 || fact.Owner.StartByte > fact.StartByte || fact.Owner.EndByte < fact.EndByte || len(fact.Expressions) == 0 {
						t.Fatalf("missing callable or occurrence identity: %+v", fact.Owner)
					}
				}
				if strings.Contains(fact.Text, "sink(value)") && strings.Contains(fact.Text, "request()") {
					t.Fatalf("compound body admitted: %q", fact.Text)
				}
			}
			if !found {
				t.Fatalf("exact operation %q absent: %#v", test.expected, facts)
			}
			if _, err := port.SourceOperationSpans("bad"+test.extension, []byte(test.invalidPrefix+"function { invalid syntax")); err == nil {
				t.Fatal("malformed syntax accepted")
			}
		})
	}
}

// TestClosureSourceOperationsPreserveExecutableOccurrences checks closure bodies without exposing literal interiors.
func TestClosureSourceOperationsPreserveExecutableOccurrences(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := registry.Close(); err != nil {
			t.Error(err)
		}
	})
	extractor, ok := registry.GetByExtension(".go")
	if !ok {
		t.Fatal("Go grammar unavailable")
	}
	port := extractor.(interface {
		SourceOperationSpans(string, []byte) ([]basetypes.SourceOperationFact, error)
	})
	const source = "package p\nfunc outer() {\n f := func(addr string) { sink(addr, `fake()` /* hidden() */) }\n _ = f\n}\n"
	ops, err := port.SourceOperationSpans("sample.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range ops {
		if op.Text != "sink(addr, `fake()` /* hidden() */)" {
			continue
		}
		found := false
		for _, expression := range op.Expressions {
			if expression.Text == "addr" {
				found = true
			}
			if expression.Text == "fake()" || expression.Text == "hidden()" {
				t.Fatalf("opaque source exposed: %q", expression.Text)
			}
		}
		if !found || op.Owner.StartLine != 3 {
			t.Fatalf("callback occurrence or owner missing: %+v", op)
		}
		return
	}
	t.Fatal("callback operation missing")
}
