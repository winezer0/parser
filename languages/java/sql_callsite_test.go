package java

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJavaSQLCallsitesKeepSameLineOwners(t *testing.T) {
	const source = `class Repo { void first() { db.prepareStatement("SELECT 1"); } void second() { db.prepareStatement("SELECT 2"); } }`
	result, err := NewJavaExtractor().Extract("Repo.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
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
		t.Fatalf("SQL callsite owners=%v, want first then second: %v", got, owners)
	}
}
