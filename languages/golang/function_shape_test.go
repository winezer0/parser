package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoVariadicParameterMetadata preserves the declaration category used by slot consumers.
func TestGoVariadicParameterMetadata(t *testing.T) {
	result, err := NewGoExtractor().Extract("variadic.go", []byte("package p\nfunc target(first string, values ...string) {}\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	values := findGoParamNode(result.Nodes, "values")
	first := findGoParamNode(result.Nodes, "first")
	if values == nil || first == nil || values.Meta[basetypes.MetaVariadic] != true || values.Meta[basetypes.MetaPosition] != 2 || first.Meta[basetypes.MetaVariadic] != nil {
		t.Fatal("variadic declaration metadata lost")
	}
}

func TestGoParamNodesUseIdentifierColumns(t *testing.T) {
	src := []byte(`package main

func Add(a, b int) int { return a + b }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		col  int
		pos  int
	}{
		{name: "a", col: 10, pos: 1},
		{name: "b", col: 13, pos: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := findGoParamNode(result.Nodes, tc.name)
			if node == nil {
				t.Fatalf("param %s not found", tc.name)
			}
			parsed := basetypes.ToNodeFromID(node.ID)
			if !parsed.IsResolved {
				t.Fatalf("param %s ID is unresolved: %s", tc.name, node.ID)
			}
			if parsed.StartLine != 3 || parsed.StartCol != tc.col {
				t.Fatalf("param %s position = (%d,%d), want (3,%d)", tc.name, parsed.StartLine, parsed.StartCol, tc.col)
			}
			if parsed.NodeKind != basetypes.KindParam || parsed.Language != basetypes.LanguageGo {
				t.Fatalf("param %s parsed as kind=%s language=%s", tc.name, parsed.NodeKind, parsed.Language)
			}
			if pos, ok := node.Meta[basetypes.MetaPosition].(int); !ok || pos != tc.pos {
				t.Fatalf("param %s position meta = %v, want %d", tc.name, node.Meta[basetypes.MetaPosition], tc.pos)
			}
		})
	}
}

// TestGoParamNodesPreserveBlankIdentifierSlot verifies blank parameters retain subsequent positions.
func TestGoParamNodesPreserveBlankIdentifierSlot(t *testing.T) {
	src := []byte(`package main

func Sink(_ string, value int) {}
`)
	result, err := NewGoExtractor().Extract("blank_param.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	value := findGoParamNode(result.Nodes, "value")
	if value == nil {
		t.Fatal("missing value parameter")
	}
	if position, ok := value.Meta[basetypes.MetaPosition].(int); !ok || position != 2 {
		t.Fatalf("value parameter position = %v, want 2", value.Meta[basetypes.MetaPosition])
	}
}

func TestGoDataflowArgOfUsesResolvedParamNode(t *testing.T) {
	src := []byte(`package foo

func Sink(s string) {}

func Driver(input string) {
	Sink(input)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	param := findGoParamNode(result.Nodes, "input")
	if param == nil {
		t.Fatal("param input not found")
	}
	for _, edge := range edgesOfKind(result.Edges, basetypes.EdgeArgOf) {
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if from.Name == "input" && to.Name == "Sink" && edge.From == param.ID {
			if !from.IsResolved || from.StartCol != 13 || from.Language != basetypes.LanguageGo {
				t.Fatalf("arg_of source parsed as %+v", from)
			}
			return
		}
	}
	t.Fatal("resolved arg_of from input to Sink not found")
}

func TestGoReturnStdQualifiedTypeMaterialized(t *testing.T) {
	src := []byte(`package foo

import "time"

func Now() time.Time {
	return time.Now()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturns {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		if to.IsResolved && to.NodeKind == basetypes.KindType && to.Name == "time.Time" && to.SystemLayer == basetypes.SystemLayerStdlib {
			found = true
			if edge.TargetModuleClass != basetypes.ModuleStandardLibrary || edge.ResolutionState != basetypes.ResolutionExternal {
				t.Fatalf("expected std classification for time.Time return edge, got %#v", edge)
			}
			break
		}
	}
	if !found {
		t.Fatal("expected resolved std time.Time return type")
	}
}

func TestGoReturnEdgesUseASTSlots(t *testing.T) {
	src := []byte(`package foo

type User struct{}

func Load() (first, second User, err error) {
	return User{}, User{}, nil
}
`)
	result, err := NewGoExtractor().Extract("slots.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"User", "User", "error"}
	got := make([]string, len(want))
	seen := make([]bool, len(want))
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturns {
			continue
		}
		position, ok := edge.Meta[basetypes.MetaReturnPosition].(int)
		if !ok || position < 0 || position >= len(want) {
			t.Fatalf("invalid return position: %#v", edge.Meta)
		}
		got[position] = basetypes.ToNodeFromID(edge.To).Name
		seen[position] = true
	}
	for position := range want {
		if !seen[position] || got[position] != want[position] {
			t.Fatalf("return slot %d = %q present=%v, want %q", position, got[position], seen[position], want[position])
		}
	}
}

func TestGoReturnEdgesRejectAnonymousCompositeTypes(t *testing.T) {
	src := []byte(`package foo

type User struct{}

func Values() ([]User, map[string]User, chan User, func() User) {
	return nil, nil, nil, nil
}
`)
	result, err := NewGoExtractor().Extract("composite.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReturns {
			t.Fatalf("anonymous composite return emitted type edge: %#v", edge)
		}
	}
	refs := 0
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReferences && basetypes.ToNodeFromID(edge.To).Name == "User" && edge.Meta[basetypes.MetaRefContext] == basetypes.RefContextType {
			refs++
		}
	}
	if refs == 0 {
		t.Fatal("anonymous composite returns did not retain User references")
	}
}

func TestGoReturnEdgesKeepNamedOuterTypes(t *testing.T) {
	src := []byte(`package foo

type User struct{}
type Box[T any] struct{ Value T }

func Values() (*User, Box[User]) {
	return nil, Box[User]{}
}
`)
	result, err := NewGoExtractor().Extract("named.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]struct {
		name  string
		raw   string
		shape string
	}{
		0: {name: "User", raw: "*User", shape: "decorated_named"},
		1: {name: "Box", raw: "Box[User]", shape: "named_generic"},
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturns {
			continue
		}
		position, ok := edge.Meta[basetypes.MetaReturnPosition].(int)
		if !ok {
			t.Fatalf("missing return position: %#v", edge)
		}
		expected, ok := want[position]
		if !ok {
			t.Fatalf("unexpected return position %d", position)
		}
		if target := basetypes.ToNodeFromID(edge.To); target.Name != expected.name {
			t.Fatalf("return %d target = %q, want %q", position, target.Name, expected.name)
		}
		if edge.Meta[basetypes.MetaDeclaredType] != expected.raw || edge.Meta[basetypes.MetaTypeShape] != expected.shape {
			t.Fatalf("return %d metadata = %#v", position, edge.Meta)
		}
		delete(want, position)
	}
	if len(want) != 0 {
		t.Fatalf("missing return slots: %#v", want)
	}
}

func TestGoPointerFieldUsesDeclaredTypeContract(t *testing.T) {
	src := []byte(`package foo

type User struct{}
type Holder struct { Value *User }
`)
	result, err := NewGoExtractor().Extract("field.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeTypedAs || basetypes.ToNodeFromID(edge.From).Name != "Value" {
			continue
		}
		if target := basetypes.ToNodeFromID(edge.To); target.Name != "User" {
			t.Fatalf("field target = %q, want User", target.Name)
		}
		if edge.Meta[basetypes.MetaTypeModifier] != "pointer" || edge.Meta[basetypes.MetaPointerDepth] != 1 {
			t.Fatalf("field metadata = %#v", edge.Meta)
		}
		return
	}
	t.Fatal("pointer field typed_as edge not found")
}

func findGoParamNode(nodes []*basetypes.Node, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == basetypes.KindParam && node.Name == name {
			return node
		}
	}
	return nil
}
