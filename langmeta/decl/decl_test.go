package decl

import (
	"strings"
	"testing"
)

func TestIsTypeDeclLine(t *testing.T) {
	testCases := []struct {
		name     string
		line     string
		expected bool
	}{
		// Go declarations.
		{"Go func", "func Foo() error", true},
		{"Go type", "type MyStruct struct{}", true},
		{"Go var", "var x int", true},
		{"Go const", "const Pi = 3.14", true},

		// Python declarations.
		{"Python def", "def foo():", true},
		{"Python class", "class MyClass:", true},
		{"Python async def", "async def foo():", true},

		// TypeScript/JavaScript declarations.
		{"TS function", "function foo() {}", true},
		{"TS async function", "async function foo() {}", true},
		{"TS interface", "interface MyInterface {}", true},
		{"TS enum", "enum MyEnum {}", true},

		// Java/C# declarations.
		{"Java public", "public void foo()", true},
		{"Java private", "private int bar()", true},
		{"C# protected", "protected void Baz()", true},
		{"C# internal", "internal void Foo()", true},

		// Rust declarations.
		{"Rust fn", "fn foo() {}", true},
		{"Rust struct", "struct MyStruct {}", true},
		{"Rust enum", "trait MyTrait {}", true},
		{"Rust trait", "trait MyTrait {}", true},
		{"Rust impl", "impl MyStruct {}", true},
		{"Rust const", "const PI: f64 = 3.14", true},

		// Swift declarations.
		{"Swift class", "class MyClass {}", true},
		{"Swift struct", "struct MyStruct {}", true},
		{"Swift enum", "enum MyEnum {}", true},
		{"Swift protocol", "protocol MyProtocol {}", true},
		{"Swift extension", "extension MyClass {}", true},

		// Declarations in function-signature form (contain parens but no equals sign or semicolon).
		{"Function signature", "foo(x int) string", true},

		// Not declarations — assignment/expression.
		{"Assignment", "x = 10", false},
		{"Expression", "a + b", false},
		{"Empty string", "", false},
		{"Statement with semicolon", "foo();", false},

		// Not declarations — control-flow keywords.
		{"If statement", "if (x > 0) {", false},
		{"For loop", "for (i := 0; i < n; i++) {", false},
		{"Switch", "switch (val) {", false},
		{"While loop", "while (running) {", false},
		{"Return", "return foo()", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := IsTypeDeclLine(tc.line)
			if result != tc.expected {
				t.Errorf("IsTypeDeclLine(%q) = %v, expected %v", tc.line, result, tc.expected)
			}
		})
	}
}

func TestProjectConfigFiles(t *testing.T) {
	files := ProjectConfigFiles()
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
