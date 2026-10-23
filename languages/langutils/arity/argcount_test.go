package arity

import (
	"context"
	"testing"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
	"github.com/winezer0/parser/tsitter/javascript"
)

func TestCountParameterRangeVariadicBounds(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "variadic only", src: "package p\nfunc f(args ...int) {}\n", want: "0..*"},
		{name: "required plus variadic", src: "package p\nfunc f(a int, args ...int) {}\n", want: "1..*"},
		{name: "fixed", src: "package p\nfunc f(a int, b int) {}\n", want: "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := parseTree(t, golang.GetLanguage(), []byte(tt.src))
			declaration := namedChildOfType(tree.RootNode(), "function_declaration")
			if declaration == nil {
				t.Fatal("function declaration not found")
			}
			got := CountFieldParameterRange(declaration, "parameters", []byte(tt.src))
			if got == nil || got.String() != tt.want {
				t.Fatalf("parameter range = %#v, want %s", got, tt.want)
			}
		})
	}
}

// TestCountGoParameters covers grouped names, unnamed inputs and nested signatures.
func TestCountGoParameters(t *testing.T) {
	for _, tc := range []struct{ signature, want string }{
		{"a, b string", "2"}, {"_, _ string", "2"}, {"a, b string, rest ...int", "2..*"},
		{"string, int", "2"}, {"...int", "0..*"}, {"callback func(...int)", "1"},
		{"callback func(a, b string), value string", "2"}, {"", "0"},
		{"a /* grouped */ , b string", "2"},
	} {
		t.Run(tc.signature, func(t *testing.T) {
			src := []byte("package sample\nfunc f(" + tc.signature + ") {}\n")
			decl := namedChildOfType(parseTree(t, golang.GetLanguage(), src).RootNode(), "function_declaration")
			got := CountGoParameters(decl.ChildByFieldName("parameters"))
			if got == nil || got.String() != tc.want {
				t.Fatalf("arity=%v, want %s", got, tc.want)
			}
		})
	}
	if CountGoParameters(nil) != nil {
		t.Fatal("nil parameters must remain unknown")
	}
}

func TestCountFieldArgumentsRejectsSpread(t *testing.T) {
	src := []byte("f(...args)\n")
	tree := parseTree(t, javascript.GetLanguage(), src)
	statement := tree.RootNode().NamedChild(0)
	if statement == nil {
		t.Fatal("expression statement not found")
	}
	call := statement.NamedChild(0)
	if call == nil {
		t.Fatal("call expression not found")
	}
	if got := CountFieldArguments(call, "arguments"); got != nil {
		t.Fatalf("spread call range = %s, want unknown", got.String())
	}
}

func TestCountParameterRangeOptionalAndNilCases(t *testing.T) {
	src := []byte("function f(a, b = 1) {}\n")
	tree := parseTree(t, javascript.GetLanguage(), src)
	declaration := namedChildOfType(tree.RootNode(), "function_declaration")
	parameters := declaration.ChildByFieldName("parameters")
	if got := CountFieldParameterRange(declaration, "parameters", src); got == nil || got.String() != "1..2" {
		t.Fatalf("optional parameter range = %#v, want 1..2", got)
	}
	if got := CountParameterRange(parameters, src); got == nil || got.String() != "1..2" {
		t.Fatalf("direct parameter range = %#v, want 1..2", got)
	}
	if got := CountNamedChildren(parameters); got == nil || got.String() != "2" {
		t.Fatalf("named parameter count = %#v, want 2", got)
	}
	if got := CountFieldNamedChildren(declaration, "parameters"); got == nil || got.String() != "2" {
		t.Fatalf("field parameter count = %#v, want 2", got)
	}
	if CountParameters(nil, nil, nil) != nil {
		t.Fatal("nil parameter node should return unknown")
	}
	if CountFieldParameterRange(declaration, "missing", src) != nil {
		t.Fatal("missing parameter field should return unknown")
	}
}

func TestCountArgumentsFixedAndIgnoredParameters(t *testing.T) {
	src := []byte("f(a, b)\n")
	tree := parseTree(t, javascript.GetLanguage(), src)
	call := tree.RootNode().NamedChild(0).NamedChild(0)
	if got := CountFieldArguments(call, "arguments"); got == nil || got.String() != "2" {
		t.Fatalf("fixed call range = %#v, want 2", got)
	}
	if CountArguments(nil) != nil {
		t.Fatal("nil argument node should return unknown")
	}
	parameters := namedChildOfType(parseTree(t, golang.GetLanguage(), []byte("package p\nfunc f(a int) {}\n")).RootNode(), "function_declaration")
	got := CountParameters(parameters.ChildByFieldName("parameters"), nil, func(*tsitter.Node, []byte) ParameterKind {
		return ParameterIgnored
	})
	if got == nil || got.String() != "0" {
		t.Fatalf("ignored parameter range = %#v, want 0", got)
	}
}

func parseTree(t *testing.T, language *tsitter.Language, src []byte) *tsitter.Tree {
	t.Helper()
	parser := tsitter.NewParser()
	parser.SetLanguage(language)
	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		parser.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tree.Close()
		parser.Close()
	})
	return tree
}

func namedChildOfType(node *tsitter.Node, kind string) *tsitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == kind {
			return child
		}
	}
	return nil
}
