package c_lang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFuncPtrTypedef(t *testing.T) {
	src := []byte(`typedef int (*Callback)(int, void*);
`)
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Callback" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		// Print all nodes for debugging
		t.Log("extracted nodes:")
		for _, n := range result.Nodes {
			t.Logf("  Kind=%s Name=%s ID=%s", n.Kind, n.Name, n.ID)
		}
		t.Fatal("expected type node 'Callback' (function pointer typedef) not found")
	}
	if typeNode.Meta == nil || typeNode.Meta[basetypes.MetaFunctionPointer] != true {
		t.Fatal("expected function pointer typedef to have function_pointer meta")
	}
}

func TestExtractFuncPtrTypedefCombined(t *testing.T) {
	src := []byte(`typedef int (*Callback)(int, void*);
typedef struct { int x; } Point;
`)
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundFuncPtr, foundStruct bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Callback" {
			foundFuncPtr = true
		}
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			foundStruct = true
		}
	}
	if !foundFuncPtr {
		t.Fatal("expected function pointer type 'Callback' not found")
	}
	if !foundStruct {
		t.Fatal("expected struct type 'Point' not found")
	}
}

func TestCFunctionPointerCallKeepsCallableTarget(t *testing.T) {
	src := []byte(`typedef int (*Callback)(int);
int apply(Callback cb) { return cb(1); }
`)
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "cb" {
			if target.NodeKind != basetypes.KindFunction && target.NodeKind != basetypes.KindMethod {
				t.Fatalf("function pointer call target kind = %q", target.NodeKind)
			}
			return
		}
	}
	t.Fatal("expected function pointer call edge to cb")
}

func TestCFunctionShapeParams(t *testing.T) {
	src := []byte(`int add(int a, int b) { return a + b; }
`)
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			if n.Meta == nil {
				t.Fatal("expected Meta on add function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) != 2 || params[0] != "a" || params[1] != "b" {
				t.Fatalf("expected params [a b], got %v", params)
			}
			ret, ok := n.Meta[basetypes.MetaReturnType].(string)
			if !ok || !strings.Contains(ret, "int") {
				t.Fatalf("expected return_type containing 'int', got %v", ret)
			}
			return
		}
	}
	t.Fatal("expected function node 'add'")
}

func TestCFunctionShapePtrParam(t *testing.T) {
	src := []byte(`void process(const char* name, int* count) {}
`)
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "process") {
			if n.Meta == nil {
				t.Fatal("expected Meta on process function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) < 2 {
				t.Fatalf("expected at least 2 params, got %v", params)
			}
			if params[0] != "name" || params[1] != "count" {
				t.Fatalf("expected params [name count], got %v", params)
			}
			for _, param := range result.Nodes {
				if param.Kind != basetypes.KindParam || param.Meta == nil {
					continue
				}
				declared, _ := param.Meta[basetypes.MetaFieldType].(string)
				if param.Name == "name" && declared != "const char*" {
					t.Fatalf("name declared type = %q, want const char*", declared)
				}
				if param.Name == "count" && declared != "int*" {
					t.Fatalf("count declared type = %q, want int*", declared)
				}
			}
			return
		}
	}
	t.Fatal("expected function node 'process'")
}

func TestCFunctionShapeUsesTypeTargets(t *testing.T) {
	result, err := NewCExtractor().Extract("test.c", []byte(`int* process(char* name) { return 0; }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns {
			continue
		}
		checked++
		if target := basetypes.ToNodeFromID(edge.To); target.NodeKind != basetypes.KindType {
			t.Fatalf("%s target kind = %q, want %q", edge.Kind, target.NodeKind, basetypes.KindType)
		}
	}
	if checked < 2 {
		t.Fatalf("checked %d type edges, want parameter and return type edges", checked)
	}
}

func TestCFunctionShapeComplexCallbackParameters(t *testing.T) {
	src := []byte(`typedef int (*Callback)(const char*, unsigned long);
void invoke(Callback cb, int values[4], const char *restrict name) {
    cb(name, values[0]);
}
`)
	result, err := NewCExtractor().Extract("callback.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantTypes := map[string]string{"cb": "Callback", "values": "int [4]", "name": "const char *restrict"}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		want, ok := wantTypes[node.Name]
		if !ok {
			continue
		}
		got, _ := node.Meta[basetypes.MetaFieldType].(string)
		if got != want {
			t.Fatalf("parameter %s declared type = %q, want %q", node.Name, got, want)
		}
		delete(wantTypes, node.Name)
	}
	if len(wantTypes) != 0 {
		t.Fatalf("missing complex callback parameters: %#v", wantTypes)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		if basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindType {
			t.Fatalf("typed_as target kind = %q, edge=%#v", basetypes.ToNodeFromID(edge.To).NodeKind, edge)
		}
	}
}

func TestCAnonymousFunctionPointerKeepsNamedTypeReferences(t *testing.T) {
	src := []byte(`typedef struct User User;
typedef struct Admin Admin;
void invoke(User (*callback)(Admin *)) {}
`)
	result, err := NewCExtractor().Extract("callback_refs.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	refs := map[string]bool{}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReferences && edge.Meta[basetypes.MetaRefContext] == basetypes.RefContextType {
			refs[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if !refs["User"] || !refs["Admin"] {
		t.Fatalf("function pointer references = %#v", refs)
	}
}

func TestExtractEnum(t *testing.T) {
	src := []byte(`enum Color {
    RED,
    GREEN,
    BLUE
};
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum type node 'Color' not found")
	}
	if enumNode.StartLine != 1 {
		t.Fatalf("expected start line 1, got %d", enumNode.StartLine)
	}
}

func TestExtractTypedef(t *testing.T) {
	src := []byte(`typedef int my_int;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "my_int" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'my_int' (typedef) not found")
	}
}

func TestExtractTypedefEmitsAliasTarget(t *testing.T) {
	result, err := NewCExtractor().Extract("alias.c", []byte("typedef unsigned long UserID;\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeAliases {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "UserID" && basetypes.ToNodeFromID(edge.To).Name == "unsigned long" {
			return
		}
	}
	t.Fatalf("expected UserID aliases unsigned long; edges=%#v", result.Edges)
}

func TestExtractConstVariable(t *testing.T) {
	src := []byte(`const int MAX_COUNT = 100;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var constNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant && n.Name == "MAX_COUNT" {
			constNode = n
			break
		}
	}
	if constNode == nil {
		t.Fatal("expected constant node 'MAX_COUNT' not found, got node kinds:")
		for _, n := range result.Nodes {
			t.Logf("  Kind=%s Name=%s", n.Kind, n.Name)
		}
	}
}

func TestExtractMacroFunc(t *testing.T) {
	src := []byte(`#define SQUARE(x) ((x) * (x))
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var macroCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMacro {
			macroCount++
		}
	}
	if macroCount < 1 {
		t.Fatal("expected at least 1 macro node for SQUARE(x)")
	}
}

func TestExtractGlobalVariable(t *testing.T) {
	src := []byte(`int global_counter = 0;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var varNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "global_counter" {
			varNode = n
			break
		}
	}
	if varNode == nil {
		t.Fatal("expected variable node 'global_counter' not found")
	}
}
