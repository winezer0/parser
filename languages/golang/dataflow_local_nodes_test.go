package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoDataflow_LocalsMaterialiseAsKindLocal Verifies that short variable declaration binding generates KindLocal node
func TestGoDataflow_LocalsMaterialiseAsKindLocal(t *testing.T) {
	src := []byte(`package foo

func Handler(x int) int {
	y := x
	z := y
	return z
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	locals := nodesOfKind(result.Nodes, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Fatal("extractor should emit KindLocal nodes for short_var_decl bindings")
	}

	names := map[string]*basetypes.Node{}
	for _, n := range locals {
		names[n.Name] = n
	}
	for _, want := range []string{"y", "z"} {
		n, ok := names[want]
		if !ok {
			t.Errorf("missing KindLocal for %q; got: %v", want, names)
			continue
		}
		if n.Kind != basetypes.KindLocal {
			t.Errorf("expected KindLocal, got %v", n.Kind)
		}
		if n.FilePath != "foo.go" {
			t.Errorf("local %q should carry file foo.go, got %q", want, n.FilePath)
		}
		if n.Language != "go" {
			t.Errorf("local %q should carry language go, got %q", want, n.Language)
		}
		if n.StartLine <= 0 {
			t.Errorf("local %q should carry a source line > 0", want)
		}
		if !n.HasNativeIdentity() {
			t.Errorf("local node ID must match its declared identity, got %q", n.ID)
		}
	}

	// each local node must have an EdgeMemberOf edge pointing to the enclosing function
	memberEdges := edgesOfKind(result.Edges, basetypes.EdgeMemberOf)
	memberOwners := map[string]string{}
	for _, e := range memberEdges {
		memberOwners[e.From] = e.To
	}
	for _, n := range locals {
		owner, ok := memberOwners[n.ID]
		if !ok {
			t.Errorf("local %q must have an EdgeMemberOf edge", n.Name)
			continue
		}
		if result.EndpointIdentity(owner).Name != "Handler" || result.EndpointIdentity(owner).FilePath != "foo.go" {
			t.Errorf("local %q's EdgeMemberOf target must be the enclosing function, got %q", n.Name, owner)
		}
	}
}

// TestGoDataflow_LocalsDedupedAcrossWalks Verifies that the same binding does not generate KindLocal repeatedly
func TestGoDataflow_LocalsDedupedAcrossWalks(t *testing.T) {
	src := []byte(`package foo

func Multi() {
	y := 1
	_ = y
	_ = y
	_ = y
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ys []string
	for _, n := range nodesOfKind(result.Nodes, basetypes.KindLocal) {
		if n.Name == "y" {
			ys = append(ys, n.ID)
		}
	}
	if len(ys) != 1 {
		t.Errorf("exactly one KindLocal row per (function, binding), got: %v", ys)
	}
}

// TestGoDataflow_RangeClauseEmitsKindLocal verifies range clauses also emit KindLocal
func TestGoDataflow_RangeClauseEmitsKindLocal(t *testing.T) {
	src := []byte(`package foo

func Iter(xs []int) int {
	total := 0
	for i, v := range xs {
		_ = i
		total += v
	}
	return total
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	names := map[string]bool{}
	for _, n := range nodesOfKind(result.Nodes, basetypes.KindLocal) {
		names[n.Name] = true
	}
	for _, want := range []string{"total", "i", "v"} {
		if !names[want] {
			t.Errorf("missing KindLocal for range binding %q", want)
		}
	}
}

// TestGoDataflow_ExplicitLocalType verifies that local var declarations preserve ownership and declared type facts.
func TestGoDataflow_ExplicitLocalType(t *testing.T) {
	src := []byte(`package foo

import "example.com/contracts"

func Run() {
	var first contracts.Runner
	var second contracts.Runner = nil
	_, _ = first, second
}
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	locals := map[string]*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Name == "first" || node.Name == "second" {
			if node.Kind == basetypes.KindVariable {
				t.Fatalf("function-local var %q materialized as package variable", node.Name)
			}
			if node.Kind == basetypes.KindLocal {
				locals[node.Name] = node
			}
		}
	}
	for _, name := range []string{"first", "second"} {
		local := locals[name]
		if local == nil {
			t.Fatalf("missing local %q", name)
		}
		memberOf, typedAs := false, false
		for _, edge := range result.Edges {
			switch {
			case edge.From == local.ID && edge.Kind == basetypes.EdgeMemberOf:
				memberOf = result.EdgeTargetIdentity(edge).Name == "Run" && result.EdgeTargetIdentity(edge).FilePath == "foo.go"
			case edge.From == local.ID && edge.Kind == basetypes.EdgeTypedAs:
				target := result.EdgeTargetIdentity(edge)
				typedAs = target.Name == "Runner" && target.PkgName == "example.com/contracts"
			case edge.To == local.ID && edge.Kind == basetypes.EdgeDefines:
				t.Fatalf("local %q must not receive a file defines edge", name)
			}
		}
		if !memberOf || !typedAs {
			t.Fatalf("local %q facts: member_of=%v typed_as=%v", name, memberOf, typedAs)
		}
	}
}
