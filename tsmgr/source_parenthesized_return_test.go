package tsmgr

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestParenthesizedReturnValues preserves exact inner values without unwrapping transformations or tuples.
func TestParenthesizedReturnValues(t *testing.T) {
	for _, language := range []struct {
		name, extension, prefix, value, suffix string
	}{
		{"Go", ".go", "package p\nfunc f(value int) int { return ", "value", " }"},
		{"Python", ".py", "def f(value):\n    return ", "value", "\n"},
		{"JavaScript", ".js", "function f(value) { return ", "value", "; }"},
		{"TypeScript", ".ts", "function f(value: number): number { return ", "value", "; }"},
		{"Java", ".java", "class C { int f(int value) { return ", "value", "; } }"},
		{"CSharp", ".cs", "class C { int F(int value) { return ", "value", "; } }"},
		{"PHP", ".php", "<?php function f($value) { return ", "$value", "; }"},
		{"Kotlin", ".kt", "fun f(value: Int): Int { return ", "value", "\n}"},
		{"Rust", ".rs", "fn f(value: i32) -> i32 { return ", "value", "; }"},
		{"C", ".c", "int f(int value) { return ", "value", "; }"},
		{"Cpp", ".cpp", "int f(int value) { return ", "value", "; }"},
	} {
		t.Run(language.name, func(t *testing.T) {
			for _, test := range []struct{ name, expression, want string }{
				{"direct", language.value, language.value},
				{"nested", "((" + language.value + "))", language.value},
				{"transformed", "((" + language.value + " + 1))", language.value + " + 1"},
			} {
				t.Run(test.name, func(t *testing.T) {
					source := language.prefix + test.expression + language.suffix
					var values []string
					for _, operation := range sourceBindingFacts(t, language.extension, source) {
						for position, value := range operation.Returns {
							if value.Text != test.expression {
								t.Fatalf("outer return identity changed: %+v", value)
							}
							value = sourceReturnValue(operation, position)
							if source[value.StartByte:value.EndByte] != value.Text {
								t.Fatalf("return source identity changed: %+v", value)
							}
							values = append(values, value.Text)
						}
					}
					if len(values) != 1 || values[0] != test.want {
						t.Fatalf("returned values=%q want=%q", values, test.want)
					}
				})
			}
		})
	}
}

// TestReturnTupleIsNotMultipleSlots distinguishes a compound value from Go's multiple results.
func TestReturnTupleIsNotMultipleSlots(t *testing.T) {
	for _, test := range []struct {
		name, extension, source string
		want                    []string
	}{
		{"Python tuple", ".py", "def f(value):\n    return ((value,))\n", []string{"(value,)"}},
		{"Rust tuple", ".rs", "fn f(value: i32) -> (i32,) { return ((value,)); }", []string{"(value,)"}},
		{"Go slots", ".go", "package p\nfunc f(value int) (int, int) { return (0), ((value)) }", []string{"0", "value"}},
		{"Go comment", ".go", "package p\nfunc f(value int) int { return (/* ignored */ (value)) }", []string{"value"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var values []string
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for position := range operation.Returns {
					value := sourceReturnValue(operation, position)
					values = append(values, value.Text)
				}
			}
			if len(values) != len(test.want) {
				t.Fatalf("returned values=%q want=%q", values, test.want)
			}
			for index := range test.want {
				if values[index] != test.want[index] {
					t.Fatalf("returned values=%q want=%q", values, test.want)
				}
			}
		})
	}
}

// sourceReturnValue selects an optional inner projection without discarding the outer return expression.
func sourceReturnValue(operation basetypes.SourceOperationFact, position int) basetypes.SyntaxFact {
	for _, inner := range operation.TransparentReturns {
		if inner.ReturnPosition == position {
			return inner.Expression
		}
	}
	return operation.Returns[position]
}
