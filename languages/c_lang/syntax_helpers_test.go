package c_lang

import (
	"context"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/c"
)

// parseCSyntaxFixture keeps the tree alive while syntax helpers inspect its nodes.
func parseCSyntaxFixture(t *testing.T, source []byte) *tsitter.Node {
	t.Helper()
	parser := tsitter.NewParser()
	if err := parser.SetLanguage(c.GetLanguage()); err != nil {
		parser.Close()
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, source)
	if err != nil {
		parser.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tree.Close()
		parser.Close()
	})
	return tree.RootNode()
}

// collectCSyntaxNodes finds nodes by grammar kind for focused helper checks.
func collectCSyntaxNodes(node *tsitter.Node, kind string) []*tsitter.Node {
	if node == nil {
		return nil
	}
	var found []*tsitter.Node
	if node.Type() == kind {
		found = append(found, node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		found = append(found, collectCSyntaxNodes(node.NamedChild(i), kind)...)
	}
	return found
}

// TestCCallAritySyntax checks zero and multiple arguments on parsed call nodes.
func TestCCallAritySyntax(t *testing.T) {
	source := []byte(`void run(void) { zero(); two(1, 2); }`)
	root := parseCSyntaxFixture(t, source)
	want := map[string]string{"zero": "0", "two": "2"}
	for _, call := range collectCSyntaxNodes(root, "call_expression") {
		name := cCallTargetName(call, source)
		arity := cCallArgCount(call)
		if arity == nil || arity.String() != want[name] {
			t.Errorf("%s arity = %v, want %s", name, arity, want[name])
		}
		delete(want, name)
	}
	if len(want) != 0 {
		t.Errorf("missing calls: %v", want)
	}
	w := &cFlowWalker{}
	for _, args := range collectCSyntaxNodes(root, "argument_list") {
		if args.NamedChildCount() == 0 && len(w.exprSources(args)) != 0 {
			t.Error("empty argument list produced a source")
		}
	}
}

// TestCNamedTypeSyntax checks tag and typedef names used by lexical bindings.
func TestCNamedTypeSyntax(t *testing.T) {
	source := []byte(`typedef int Count;
struct S { int x; }; union U { int x; }; enum E { V };
void run(void) { struct S s; union U u; enum E e; Count n; unsigned long wide; }
`)
	root := parseCSyntaxFixture(t, source)
	want := map[string]string{"s": "S", "u": "U", "e": "E", "n": "Count", "wide": "unsigned long"}
	for _, decl := range collectCSyntaxNodes(root, "declaration") {
		name := ""
		for i := 0; i < int(decl.NamedChildCount()); i++ {
			child := decl.NamedChild(i)
			if child != nil && child.Type() != "type_identifier" && child.Type() != "primitive_type" && child.Type() != "struct_specifier" && child.Type() != "union_specifier" && child.Type() != "enum_specifier" && child.Type() != "sized_type_specifier" {
				name = cExtractDeclaratorName(child, source)
			}
		}
		if expected, ok := want[name]; ok {
			if got := cExtractDeclType(decl, source); got != expected {
				t.Errorf("%s type = %q, want %q", name, got, expected)
			}
			delete(want, name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing named declarations: %v", want)
	}
}

// TestCUnrelatedSyntaxIsIgnored checks helper guards on real but unrelated nodes.
func TestCUnrelatedSyntaxIsIgnored(t *testing.T) {
	source := []byte(`void run(void) {}`)
	root := parseCSyntaxFixture(t, source)
	if cCallArgCount(root) != nil || cCallTargetName(root, source) != "" || cCastValue(root) != nil || cReturnType(root, source) != "" || cExtractDeclType(root, source) != "" || cIsFieldExprWrite(root) {
		t.Error("translation unit produced a callable or declaration fact")
	}
	w := &cFlowWalker{}
	w.handleCDeclaration(root)
	w.handleCAssignment(root)
	w.handleCCall(root)
	w.handleCReturn(root)
	for _, body := range collectCSyntaxNodes(root, "compound_statement") {
		if len(w.exprSources(body)) != 0 {
			t.Error("empty function body produced a value source")
		}
	}
	if got := cFunctionVisibility(root, source); got != basetypes.VisibilityPublic {
		t.Errorf("translation unit visibility = %q", got)
	}
	if cParameterNames(root, source) != nil || (&CHandler{}).cDeclarationContext(nil) != nil {
		t.Error("unrelated syntax produced parameter or lexical bindings")
	}
	if got := cOwnerAtNode(&functions.FunctionBodyIndex{ByID: map[string]functions.FunctionBody{}}, root); got != "" {
		t.Errorf("empty function index owner = %q", got)
	}
	w.seedCLocals()
	emitCCompositeTypeReferences("", basetypes.DeclaredTypeRef{}, root, nil, 1)
}

// TestCVisibilityAndConstantExpressionSyntax keeps static visibility and nonliteral constants distinct.
func TestCVisibilityAndConstantExpressionSyntax(t *testing.T) {
	source := []byte(`static int hidden(void) { return 1; }
int public_fn(void) { return 2; }
const int computed = 1 + 2;
`)
	root := parseCSyntaxFixture(t, source)
	if got := cFunctionVisibility(nil, source); got != basetypes.VisibilityPublic {
		t.Errorf("nil visibility = %q", got)
	}
	want := map[string]string{"hidden": basetypes.VisibilityPrivate, "public_fn": basetypes.VisibilityPublic}
	for _, fn := range collectCSyntaxNodes(root, "function_definition") {
		name := cExtractDeclaratorName(fn.ChildByFieldName("declarator"), source)
		if got := cFunctionVisibility(fn, source); got != want[name] {
			t.Errorf("%s visibility = %q, want %q", name, got, want[name])
		}
		delete(want, name)
	}
	if len(want) != 0 {
		t.Errorf("missing functions: %v", want)
	}
	for _, decl := range collectCSyntaxNodes(root, "declaration") {
		if got, ok := cConstLiteralValue(decl, source); ok || got != "" {
			t.Errorf("computed constant treated as literal: %q, %v", got, ok)
		}
	}
}

// TestCBooleanSyntaxKinds records the grammar's literals and ordinary null identifier.
func TestCBooleanSyntaxKinds(t *testing.T) {
	source := []byte(`void run(void) { _Bool yes = true; _Bool no = false; void *ptr = null; }`)
	root := parseCSyntaxFixture(t, source)
	for _, kind := range []string{"true", "false"} {
		if nodes := collectCSyntaxNodes(root, kind); len(nodes) != 1 {
			t.Errorf("%s grammar nodes = %d, want 1", kind, len(nodes))
		}
	}
	if nodes := collectCSyntaxNodes(root, "null"); len(nodes) != 0 {
		t.Errorf("null has dedicated grammar nodes: %d", len(nodes))
	}
	seen := map[string]bool{}
	for _, identifier := range collectCSyntaxNodes(root, "identifier") {
		seen[identifier.Content(source)] = true
	}
	if !seen["null"] {
		t.Error("null not represented as identifier")
	}
}
