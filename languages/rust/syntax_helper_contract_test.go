package rust

import (
	"context"
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/rust"
)

// TestRustSyntaxHelpersPreserveDeclarationAndIndexParts verifies AST helper boundaries.
func TestRustSyntaxHelpersPreserveDeclarationAndIndexParts(t *testing.T) {
	const source = `fn run(left: i32, right: i32) { let values = [left, right]; { let item = values[0]; } }`
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(rust.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()
	function := findRustSyntaxNode(root, "function_item")
	declaration := findRustSyntaxNode(root, "let_declaration")
	index := findRustSyntaxNode(root, "index_expression")
	if function == nil || declaration == nil || index == nil {
		t.Fatalf("function=%v declaration=%v index=%v", function, declaration, index)
	}
	if got := rustArgCount(function); got == nil || !got.IsExact() || got.Min != 2 {
		t.Fatalf("function arity=%v", got)
	}
	if line, col := rustBindingScopeEnd(declaration); line != 1 || col <= 0 {
		t.Fatalf("binding scope=%d:%d", line, col)
	}
	value, key := rustIndexParts(index)
	if value == nil || key == nil || value.Content([]byte(source)) != "values" || key.Content([]byte(source)) != "0" {
		t.Fatalf("index parts value=%v key=%v", value, key)
	}
	nilLine, nilCol := rustBindingScopeEnd(nil)
	if rustArgCount(nil) != nil || nilLine != 0 || nilCol != 0 {
		t.Fatal("nil syntax helpers produced facts")
	}
	if value, key := rustIndexParts(nil); value != nil || key != nil {
		t.Fatalf("nil index parts=%v,%v", value, key)
	}
}

// TestRustQualifiedTypeLookupStaysWithinModulePath verifies scoped type discovery.
func TestRustQualifiedTypeLookupStaysWithinModulePath(t *testing.T) {
	const source = `mod api { mod v1 { struct Client; trait Service {} } }
struct Client;`
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(rust.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()
	node, line, _, kind := findTypeNodeInAST(root, "crate::api::v1::Client", []byte(source))
	if node == nil || line != 0 || kind != basetypes.KindType {
		t.Fatalf("client node=%v line=%d kind=%q", node, line, kind)
	}
	node, _, _, kind = findTypeNodeInAST(root, "api::v1::Service", []byte(source))
	if node == nil || kind != basetypes.KindInterface {
		t.Fatalf("service node=%v kind=%q", node, kind)
	}
	if node, _, _, _ := findTypeNodeInAST(root, "api::v1::Missing", []byte(source)); node != nil {
		t.Fatalf("missing node=%v", node)
	}
}

// TestRustHTTPCallClassificationUsesExactReceiverEvidence verifies framework call categories.
func TestRustHTTPCallClassificationUsesExactReceiverEvidence(t *testing.T) {
	const source = `fn run(url: &str) {
    reqwest::get(url);
    query.get("page");
    path.value();
    json.decode();
    reqwest::Client.get(url);
    axum::Json(url).into_response();
    Extension.get();
}`
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(rust.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	want := map[string]string{
		"reqwest::get":                  rustSemanticHTTPClient,
		"query.get":                     rustSemanticQueryGet,
		"path.value":                    rustSemanticPathValue,
		"json.decode":                   rustSemanticRequestBinding,
		"reqwest::Client.get":           rustSemanticHTTPClient,
		"axum::Json(url).into_response": rustSemanticResponseEncode,
		"Extension.get":                 "",
	}
	seen := map[string]string{}
	visitRustSyntaxNodes(tree.RootNode(), func(node *sitter.Node) bool {
		if node.Type() != "call_expression" {
			return true
		}
		fn := node.ChildByFieldName("function")
		if fn == nil {
			return true
		}
		name := fn.Content([]byte(source))
		if _, ok := want[name]; ok {
			seen[name] = classifyRustCall(fn, []byte(source)).category
		}
		return true
	})
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("categories=%v, want %v", seen, want)
	}
	if isRustHTTPMethod("connect") {
		t.Fatal("unsupported HTTP method must not be classified as a client call")
	}
}

// findRustSyntaxNode returns the first node whose type matches want.
func findRustSyntaxNode(node *sitter.Node, want string) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == want {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		if found := findRustSyntaxNode(node.NamedChild(index), want); found != nil {
			return found
		}
	}
	return nil
}

// visitRustSyntaxNodes walks a syntax tree until visit returns false.
func visitRustSyntaxNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil || !visit(node) {
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		visitRustSyntaxNodes(node.NamedChild(index), visit)
	}
}
