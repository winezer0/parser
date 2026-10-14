package csharp

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpSQLCallsitesRequireStaticQuery(t *testing.T) {
	const source = `class Repo {
    void Load(object db, string query) {
        db.FromSqlRaw("SELECT * FROM users");
        db.ExecuteSqlInterpolated($"DELETE FROM users WHERE id = {1}");
        db.FromSqlRaw(query);
    }
}`
	result, err := NewCSharpExtractor().Extract("Repo.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Load" {
			owner = node.ID
			break
		}
	}
	if owner == "" {
		t.Fatal("missing Load method")
	}
	want := map[int]string{3: "FromSqlRaw", 4: "ExecuteSqlInterpolated"}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != owner || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaSQLCallsite {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaSQLFunction] != expected || edge.SourceCol != 11 {
				t.Errorf("line %d SQL edge=%#v", edge.Line, edge)
			}
			seen[edge.Line] = true
			continue
		}
		t.Errorf("unexpected SQL callsite edge=%#v", edge)
	}
	if !seen[3] || !seen[4] || len(seen) != len(want) {
		t.Fatalf("SQL callsites=%v, want %v", seen, want)
	}
}

func TestCSharpSQLCallsitesKeepSameLineMethodOwners(t *testing.T) {
	const source = `class Repo { void First(object db) { db.FromSqlRaw("SELECT 1"); } void Second(object db) { db.FromSqlRaw("SELECT 2"); } }`
	result, err := NewCSharpExtractor().Extract("Repo.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["First"] == "" || owners["Second"] == "" {
		t.Fatalf("missing method owners: %v", owners)
	}
	type callsite struct {
		col   int
		owner string
	}
	var got []callsite
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			got = append(got, callsite{col: edge.SourceCol, owner: edge.From})
		}
	}
	sort.Slice(got, func(i, j int) bool { return got[i].col < got[j].col })
	if len(got) != 2 {
		t.Fatalf("SQL callsites=%v, want two", got)
	}
	if got[0].owner != owners["First"] || got[1].owner != owners["Second"] {
		t.Fatalf("same-line SQL owners=%v, want First then Second", got)
	}
}
