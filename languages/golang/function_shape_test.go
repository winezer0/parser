package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
		{name: "a", col: 9, pos: 0},
		{name: "b", col: 12, pos: 1},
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
			if !from.IsResolved || from.StartCol != 12 || from.Language != basetypes.LanguageGo {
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

func findGoParamNode(nodes []*basetypes.Node, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == basetypes.KindParam && node.Name == name {
			return node
		}
	}
	return nil
}
