package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinGenericBoundFacts checks source bounds on class and function parameters.
func TestKotlinGenericBoundFacts(t *testing.T) {
	const source = "class Box<T : Number>(val value: T)\nfun <R : CharSequence> first(value: R): R = value\n"
	result, err := NewKotlinExtractor().Extract("generic.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"T": "Number", "R": "CharSequence"}
	seen := map[string]bool{}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindType || node.Kind == basetypes.KindFunction) {
			owners[node.Name] = node.ID
		}
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindGenericParam {
			continue
		}
		bound, _ := node.Meta[basetypes.MetaBound].(string)
		if bound != want[node.Name] {
			t.Errorf("generic %s bound=%q, want %q", node.Name, bound, want[node.Name])
		}
		seen[node.Name] = true
		wantOwner := map[string]string{"T": "Box", "R": "first"}[node.Name]
		owned := false
		for _, edge := range result.Edges {
			if edge != nil && edge.Kind == basetypes.EdgeMemberOf && edge.From == node.ID && edge.To == owners[wantOwner] {
				owned = true
			}
		}
		if !owned {
			t.Errorf("generic %s missing member_of %s", node.Name, wantOwner)
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("missing generic parameter %s", name)
		}
	}
}

// TestKotlinWhereConstraintsKeepEachBound checks Kotlin's separate where clause.
func TestKotlinWhereConstraintsKeepEachBound(t *testing.T) {
	const source = "fun <R> choose(value: R): R where R : CharSequence, R : Comparable<R> = value\n"
	result, err := NewKotlinExtractor().Extract("where.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var generic *basetypes.Node
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindGenericParam && node.Name == "R" {
			generic = node
		}
	}
	if generic == nil {
		t.Fatal("missing generic parameter R")
	}
	if bound, _ := generic.Meta[basetypes.MetaBound].(string); bound != "CharSequence & Comparable<R>" {
		t.Fatalf("bound = %q", bound)
	}
	got := map[string]bool{}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeTypedAs && edge.From == generic.ID {
			got[result.EdgeTargetIdentity(edge).Name] = true
		}
	}
	if !got["CharSequence"] || !got["Comparable"] || len(got) != 2 {
		t.Fatalf("bound type targets = %#v", got)
	}
}
