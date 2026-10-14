package kotlin

import (
	"context"
	"testing"

	sitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// TestKotlinGrammarExpressionShapes checks the AST forms used for bounded flow.
func TestKotlinGrammarExpressionShapes(t *testing.T) {
	source := []byte(`@RequestMapping(path = "/x", method = RequestMethod.GET)
@RequestMapping(path = "/bad", method = RequestMethod.UNKNOWN)
@RequestMapping(path = "/other", method = Other.GET)
fun f(x: Int) {
 val copy = (x)
 val result = (f(x))
}`)
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, source)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	var simpleParen, callParen, enumMethod, unknownMethod, otherMethod, argument *sitter.Node
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		text := node.Content(source)
		switch {
		case node.Type() == "parenthesized_expression" && text == "(x)":
			simpleParen = node
		case node.Type() == "parenthesized_expression" && text == "(f(x))":
			callParen = node
		case node.Type() == "navigation_expression" && text == "RequestMethod.GET":
			enumMethod = node
		case node.Type() == "navigation_expression" && text == "RequestMethod.UNKNOWN":
			unknownMethod = node
		case node.Type() == "navigation_expression" && text == "Other.GET":
			otherMethod = node
		case node.Type() == "value_argument" && text == "x":
			argument = node
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(tree.RootNode())
	if simpleParen == nil || callParen == nil || enumMethod == nil || unknownMethod == nil || otherMethod == nil || argument == nil {
		t.Fatalf("missing grammar forms: simple=%t call=%t enum=%t arg=%t", simpleParen != nil, callParen != nil, enumMethod != nil, argument != nil)
	}
	w := &ktFlowWalker{src: source}
	if !isKotlinBaseSource(simpleParen) || !w.isSimpleFlowRoot(simpleParen) {
		t.Fatal("parenthesized identifier is not a base source")
	}
	if isKotlinBaseSource(callParen) || w.isSimpleFlowRoot(callParen) || ktUnderlyingCallExpression(callParen) == nil {
		t.Fatal("parenthesized call lost its distinct flow classification")
	}
	if kotlinStaticRequestMethod(enumMethod, source) != "GET" {
		t.Fatal("RequestMethod.GET not recognized")
	}
	if kotlinStaticRequestMethod(unknownMethod, source) != "" || kotlinStaticRequestMethod(otherMethod, source) != "" {
		t.Fatal("nonstandard enum was accepted as an HTTP method")
	}
	if expression := w.kotlinValueArgumentExpr(argument); expression == nil || expression.Content(source) != "x" {
		t.Fatal("direct argument lost its expression")
	}
}
