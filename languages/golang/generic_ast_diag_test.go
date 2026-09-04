package golang

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestGenericParamConstraintAST(t *testing.T) {
	src := []byte(`package main
func GenericFunction[T any](items []T) T {
	var zero T
	return zero
}
func GenericFunctionWithConstraint[T ~int | ~float64](a, b T) T {
	return a + b
}
type Container[T any] struct {
	Value T
}
`)
	parser := tsitter.NewParser()
	parser.SetLanguage(golang.GetLanguage())
	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()

	var buf string
	var walk func(n *tsitter.Node, depth int)
	walk = func(n *tsitter.Node, depth int) {
		if n == nil {
			return
		}
		indent := ""
		for i := 0; i < depth; i++ {
			indent += "  "
		}
		ntype := n.Type()
		content := n.Content(src)
		field := ""
		p := n.Parent()
		if p != nil {
			for i := 0; i < int(p.ChildCount()); i++ {
				c := p.Child(i)
				if c != nil && c.Equal(n) {
					fn := p.FieldNameForChild(i)
					if fn != "" {
						field = " [" + fn + "]"
					}
					break
				}
			}
		}
		named := ""
		if !n.IsNamed() {
			named = " (anon)"
		}
		buf += fmt.Sprintf("%s%s%s: %q%s\n", indent, ntype, named, content, field)

		if ntype == "type_parameter_declaration" {
			buf += fmt.Sprintf("%s  -- named children:\n", indent)
			for i := 0; i < int(n.NamedChildCount()); i++ {
				c := n.NamedChild(i)
				if c == nil {
					continue
				}
				fn := n.FieldNameForChild(i)
				buf += fmt.Sprintf("%s    [%d] type=%s content=%q field=%q\n", indent, i, c.Type(), c.Content(src), fn)
			}
			buf += fmt.Sprintf("%s  -- all children (including unnamed):\n", indent)
			for i := 0; i < int(n.ChildCount()); i++ {
				c := n.Child(i)
				if c == nil {
					continue
				}
				buf += fmt.Sprintf("%s    [%d] type=%s named=%v content=%q\n", indent, i, c.Type(), c.IsNamed(), c.Content(src))
			}
		}

		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), depth+1)
		}
	}
	walk(root, 0)

	// Write the optional diagnostic dump to an isolated temporary directory.
	t.Log("\n" + buf)
	dumpPath := filepath.Join(t.TempDir(), "generic_ast_dump.txt")
	if err := os.WriteFile(dumpPath, []byte(buf), 0644); err != nil {
		t.Fatal(err)
	}
}

// TestGenericParamConstraintEdge verifies the two-layer scheme of generic parameters:
// 1. Typed_as edges must be fully covered (complex constraints cover "any")
// 2. meta.bound contains the original constraint text
func TestGenericParamConstraintEdge(t *testing.T) {
	src := []byte(`package main

func GenericFunction[T any](items []T) T {
	var zero T
	return zero
}

func GenericFunctionWithConstraint[T ~int | ~float64](a, b T) T {
	return a + b
}

type Container[T any] struct {
	Value T
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Collect generic parameter nodes
	var gpNodes []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam {
			gpNodes = append(gpNodes, n)
		}
	}
	if len(gpNodes) != 3 {
		t.Fatalf("expected 3 generic_param nodes, got %d", len(gpNodes))
	}

	// Verify typed_as coverage: all 3 generic parameters have typed_as edges
	// Use ParseToNode to determine whether the source node is a generic parameter instead of hardcoding #tparam: format
	gpTypedAs := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs {
			tn := basetypes.ToNodeFromID(e.From)
			if tn.NodeKind == basetypes.KindGenericParam {
				gpTypedAs++
				t.Logf("generic_param typed_as: %s → %s", e.From, e.To)
			}
		}
	}
	if gpTypedAs != 4 {
		t.Errorf("expected 4 generic_param typed_as edges (T:any + T:int + T:float64 + T:any), got %d", gpTypedAs)
	}

	// Validate meta.bound: ~int | ~float64 should preserve original text
	foundComplexBound := false
	for _, n := range gpNodes {
		bound, _ := n.Meta[basetypes.MetaBound].(string)
		t.Logf("generic_param %s bound=%q", n.Name, bound)
		if n.Name == "T" && strings.Contains(bound, "~int") {
			foundComplexBound = true
		}
	}
	if !foundComplexBound {
		t.Error("expected meta.bound to contain '~int | ~float64' for constrained generic param")
	}

	// Verify that normal parameter typed_as edges are not affected (excluding generic parameters)
	paramTypedAs := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs {
			tn := basetypes.ToNodeFromID(e.From)
			if tn.NodeKind != basetypes.KindGenericParam {
				paramTypedAs++
			}
		}
	}
	if paramTypedAs < 3 {
		t.Errorf("expected at least 3 regular param typed_as edges, got %d", paramTypedAs)
	}
}
