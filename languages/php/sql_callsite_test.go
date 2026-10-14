package php

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPHPSQLCallsitesKeepSameLineOwners(t *testing.T) {
	const source = `<?php class Repo { function first() { DB::select("SELECT 1"); } function second() { DB::select("SELECT 2"); } }`
	result, err := NewPHPExtractor().Extract("Repo.php", []byte(source), nil)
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
		t.Fatalf("SQL callsite owners=%v, want first then second", got)
	}
}

func TestPHPSQLCallsiteInsideClosureUsesClosureOwner(t *testing.T) {
	const source = `<?php class Repo { function load() { $query = function() { DB::select("SELECT 1"); }; } }`
	result, err := NewPHPExtractor().Extract("Repo.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodID, closureID, sqlOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "load" {
			methodID = node.ID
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
	if methodID == "" || closureID == "" || sqlOwner != closureID || sqlOwner == methodID {
		t.Fatalf("method=%q closure=%q SQL owner=%q, want closure", methodID, closureID, sqlOwner)
	}
}
