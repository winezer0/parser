package syntax

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLexicalGrammarFields pins declaration shapes that differ across Java grammar nodes.
func TestLexicalGrammarFields(t *testing.T) {
	cases := []struct {
		name, source, kind string
		fields             map[string]string
		children           []string
	}{
		{"basic-for", "class C { void f() { for (int i=0,j=i; i<1; i++) {} } }", "for_statement",
			map[string]string{"init": "local_variable_declaration", "condition": "binary_expression", "update": "update_expression", "body": "block"}, nil},
		{"enhanced-for", "class C { void f(Object[] xs) { for (Object x : xs) {} } }", "enhanced_for_statement",
			map[string]string{"name": "identifier", "type": "type_identifier", "value": "identifier", "body": "block"}, nil},
		{"resource", "class C { void f() { try (R r = make()) {} } }", "resource",
			map[string]string{"name": "identifier", "type": "type_identifier", "value": "method_invocation"}, nil},
		{"catch", "class C { void f() { try {} catch (A | B e) {} } }", "catch_formal_parameter",
			map[string]string{"name": "identifier", "type": ""}, []string{"catch_type", "identifier"}},
		{"single-lambda", "class C { Object f = x -> x; }", "lambda_expression",
			map[string]string{"parameters": "identifier", "body": "identifier"}, nil},
		{"inferred-lambda", "class C { Object f = (x,y) -> x; }", "lambda_expression",
			map[string]string{"parameters": "inferred_parameters", "body": "identifier"}, nil},
		{"typed-lambda", "class C { Object f = (Object x) -> x; }", "lambda_expression",
			map[string]string{"parameters": "formal_parameters", "body": "identifier"}, nil},
		{"instanceof", "class C { boolean f(Object o) { return o instanceof String s; } }", "instanceof_expression",
			map[string]string{"left": "identifier", "right": "type_identifier", "name": "identifier", "pattern": ""}, nil},
		{"record-pattern", "class C { boolean f(Object o) { return o instanceof Pair(String s, Object t); } }", "record_pattern",
			map[string]string{"name": "", "type": ""}, []string{"identifier", "record_pattern_body"}},
		{"type-pattern", "class C { int f(Object o) { return switch(o) { case String s when !s.isEmpty() -> 1; default -> 0; }; } }", "type_pattern",
			map[string]string{"name": "", "type": ""}, []string{"type_identifier", "identifier"}},
		{"guard", "class C { int f(Object o) { return switch(o) { case String s when !s.isEmpty() -> 1; default -> 0; }; } }", "switch_label",
			map[string]string{"name": "", "condition": ""}, []string{"pattern", "guard"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := parseSyntax(t, tc.source)
			node := findSyntax(root, tc.kind)
			require.NotNil(t, node)
			for field, want := range tc.fields {
				child := node.ChildByFieldName(field)
				if want == "" {
					require.Nil(t, child, field)
					continue
				}
				require.NotNil(t, child, field)
				require.Equal(t, want, child.Type(), field)
			}
			if tc.children != nil {
				var children []string
				for i := 0; i < int(node.NamedChildCount()); i++ {
					children = append(children, node.NamedChild(i).Type())
				}
				require.Equal(t, tc.children, children)
			}
		})
	}
}
