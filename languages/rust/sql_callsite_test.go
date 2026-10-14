package rust

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustSQLCallsiteKeepsCallableOwner verifies sqlx calls retain their enclosing Rust function.
func TestRustSQLCallsiteKeepsCallableOwner(t *testing.T) {
	const source = "fn load() { sqlx::query!(\"SELECT id FROM users\"); }\n"
	result, err := NewRustExtractor().Extract("sql.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	ownerID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "load" {
			ownerID = node.ID
			break
		}
	}
	if ownerID == "" {
		t.Fatal("missing load function")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && edge.Line == 1 && edge.Meta[basetypes.MetaSQLFunction] == "sqlx::query" && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			return
		}
	}
	t.Fatal("missing owned SQL callsite edge")
}

func TestRustSQLCallsitesKeepSameLineOwners(t *testing.T) {
	const source = `fn first() { sqlx::query!("SELECT 1"); } fn second() { sqlx::query!("SELECT 2"); }`
	result, err := NewRustExtractor().Extract("repo.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	type callsite struct {
		column int
		owner  string
	}
	var got []callsite
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			got = append(got, callsite{column: edge.SourceCol, owner: edge.From})
		}
	}
	sort.Slice(got, func(i, j int) bool { return got[i].column < got[j].column })
	if owners["first"] == "" || owners["second"] == "" || len(got) != 2 {
		t.Fatalf("SQL callsites=%v, method owners=%v", got, owners)
	}
	if got[0].owner != owners["first"] || got[1].owner != owners["second"] {
		t.Fatalf("SQL callsite owners=%v, want first then second", got)
	}
}

func TestRustSQLCallsiteInsideClosureUsesClosureOwner(t *testing.T) {
	const source = `fn outer() { let calc = || { sqlx::query!("SELECT 1"); }; }`
	result, err := NewRustExtractor().Extract("repo.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, closureID, sqlOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			sqlOwner = edge.From
		}
	}
	if functionID == "" || closureID == "" || sqlOwner != closureID || sqlOwner == functionID {
		t.Fatalf("function=%q closure=%q SQL owner=%q, want closure", functionID, closureID, sqlOwner)
	}
}
