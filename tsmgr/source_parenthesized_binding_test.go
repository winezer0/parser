package tsmgr

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestParenthesizedResultLanguages checks transparent result syntax using every registered target grammar.
func TestParenthesizedResultLanguages(t *testing.T) {
	for _, language := range []struct {
		name, extension, prefix, declaration, suffix, target string
	}{
		{name: "Python", extension: ".py", prefix: "def f():\n    ", declaration: "received = ", suffix: "\n", target: "received"},
		{name: "JavaScript", extension: ".js", prefix: "function f() { ", declaration: "const received = ", suffix: "; }", target: "received"},
		{name: "TypeScript", extension: ".ts", prefix: "function f() { ", declaration: "const received = ", suffix: "; }", target: "received"},
		{name: "Java", extension: ".java", prefix: "class C { int f() { ", declaration: "int received = ", suffix: "; return received; } }", target: "received"},
		{name: "CSharp", extension: ".cs", prefix: "class C { int F() { ", declaration: "int received = ", suffix: "; return received; } }", target: "received"},
		{name: "PHP", extension: ".php", prefix: "<?php function f() { ", declaration: "$received = ", suffix: "; }", target: "$received"},
		{name: "Kotlin", extension: ".kt", prefix: "fun f() { ", declaration: "val received = ", suffix: "\n}", target: "received"},
		{name: "Rust", extension: ".rs", prefix: "fn f() { ", declaration: "let received = ", suffix: "; }", target: "received"},
		{name: "C", extension: ".c", prefix: "void f() { ", declaration: "int received = ", suffix: "; }", target: "received"},
		{name: "Cpp", extension: ".cpp", prefix: "void f() { ", declaration: "int received = ", suffix: "; }", target: "received"},
	} {
		t.Run(language.name, func(t *testing.T) {
			for _, test := range []struct {
				name, value string
				want        bool
			}{
				{name: "direct value", value: "target()", want: true},
				{name: "nested parentheses", value: "((target()))", want: true},
				{name: "transformed value", value: "(target() + other())"},
			} {
				t.Run(test.name, func(t *testing.T) {
					source := language.prefix + language.declaration + test.value + language.suffix
					result, matched := findDirectTargetResult(sourceBindingFacts(t, language.extension, source), language.target)
					if matched != test.want {
						t.Fatalf("direct binding=%v want=%v", matched, test.want)
					}
					if matched && (result.ReturnPosition != 0 || source[result.Call.StartByte:result.Call.EndByte] != result.Call.Text) {
						t.Fatalf("wrong result identity: %+v", result)
					}
				})
			}
		})
	}
}

// findDirectTargetResult selects the exact inner call without accepting transformed values.
func findDirectTargetResult(facts []basetypes.SourceOperationFact, target string) (basetypes.SourceResultSyntaxFact, bool) {
	for _, fact := range facts {
		for _, result := range fact.Results {
			if result.Target.Text == target && result.Call.Text == "target()" {
				return result, true
			}
		}
	}
	return basetypes.SourceResultSyntaxFact{}, false
}
