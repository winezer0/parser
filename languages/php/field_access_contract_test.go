package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPFieldReceiverSourceOrder checks same-line scopes and assignments.
func TestPHPFieldReceiverSourceOrder(t *testing.T) {
	const source = "<?php\nclass A { public int $x; }\nclass B { public int $x; }\nfunction first() { $p = new A(); $p->x += 1; } function second() { $p = new B(); $p->x += 1; }\nfunction temporal() { $p->x += 1; $p = new B(); $p->x += 1; $p = 42; $p->x += 1; }\n"
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("source_order.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			type site struct{ line, col int }
			want := map[site]struct{ owner, receiver string }{
				{4, 34}: {"first", "A"}, {4, 82}: {"second", "B"},
				{5, 23}: {"temporal", "$p"}, {5, 49}: {"temporal", "B"}, {5, 70}: {"temporal", "$p"},
			}
			owners := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction {
					owners[node.Name] = node.ID
				}
			}
			seen := map[site]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				key := site{edge.Line, edge.SourceCol}
				expected, ok := want[key]
				if !ok {
					continue
				}
				if seen[key] == nil {
					seen[key] = map[basetypes.EdgeKind]int{}
				}
				seen[key][edge.Kind]++
				target := basetypes.ToNodeFromID(edge.To)
				if edge.From != owners[expected.owner] || edge.SourceFile != "source_order.php" || target.NodeKind != basetypes.KindField || target.Name != "x" || target.TypeName != expected.receiver {
					t.Errorf("site %#v fact = %#v, target = %#v, want %#v", key, edge, target, expected)
				}
				if expected.receiver == "$p" && edge.Meta[basetypes.MetaReceiverType] != nil || expected.receiver != "$p" && edge.Meta[basetypes.MetaReceiverType] != expected.receiver {
					t.Errorf("site %#v receiver evidence = %#v", key, edge.Meta)
				}
			}
			for key := range want {
				if seen[key][basetypes.EdgeReads] != 1 || seen[key][basetypes.EdgeWrites] != 1 {
					t.Errorf("site %#v facts = %#v, want one read and write", key, seen[key])
				}
			}
		})
	}
}

// TestPHPDistinctSameLineWritesRemainDistinct checks structural and full-flow deduplication.
func TestPHPDistinctSameLineWritesRemainDistinct(t *testing.T) {
	src := []byte(`<?php
class Item { public int $x; }
function run() {
    $p = new Item();
    $p->x = 1; $p->x = 2;
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("same_line.php", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			ownerID, fieldID := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					ownerID = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Item" {
					fieldID = node.ID
				}
			}
			if ownerID == "" || fieldID == "" {
				t.Fatalf("missing owner or field: owner=%q field=%q", ownerID, fieldID)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.From != ownerID || edge.Kind != basetypes.EdgeWrites || edge.Line != 5 {
					continue
				}
				seen[edge.SourceCol]++
				if edge.To != fieldID {
					t.Errorf("write target = %q, want %q", edge.To, fieldID)
				}
			}
			if seen[5] != 1 || seen[16] != 1 || len(seen) != 2 {
				t.Errorf("same-line write columns = %#v, want one each at 5 and 16", seen)
			}
		})
	}
}

// TestPHPCompoundAndUpdateFieldAccesses require both directions at each site.
func TestPHPCompoundAndUpdateFieldAccesses(t *testing.T) {
	src := []byte(`<?php
class Item { public int $x; }
function run() {
    $p = new Item();
    $p->x += 1;
    $p->x++;
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("compound.php", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if (edge.Line != 5 && edge.Line != 6) || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[basetypes.EdgeKind]int{}
				}
				seen[edge.Line][edge.Kind]++
			}
			for _, line := range []int{5, 6} {
				if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
					t.Errorf("line %d field facts = %#v, want one read and one write", line, seen[line])
				}
			}
		})
	}
}
