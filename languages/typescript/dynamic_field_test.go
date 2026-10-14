package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSDynamicFieldFactsAcrossModes preserves unknown keys without resolving them to a declared field.
func TestTSDynamicFieldFactsAcrossModes(t *testing.T) {
	const source = `class Box { x = 0; }
function run(key: string) {
 const b = new Box();
 const a = b[key];
 b[key] = 1;
 b[key] += 2;
 b[key]++;
 const c = b['x'];
 b['x'] = 3;
}`
	type site struct {
		kind      basetypes.EdgeKind
		line, col int
	}
	want := map[site]bool{
		{basetypes.EdgeReads, 4, 12}: true,
		{basetypes.EdgeWrites, 5, 2}: true,
		{basetypes.EdgeReads, 6, 2}:  true,
		{basetypes.EdgeWrites, 6, 2}: true,
		{basetypes.EdgeReads, 7, 2}:  true,
		{basetypes.EdgeWrites, 7, 2}: true,
		{basetypes.EdgeReads, 8, 12}: false,
		{basetypes.EdgeWrites, 9, 2}: false,
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.options).Extract("dynamic-field.ts", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fieldID := tsFindFieldNodeID(result, "Box", "x")
			if fieldID == "" {
				t.Fatal("missing Box.x field")
			}
			owner := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "[key]" {
					t.Fatalf("dynamic key materialized: %#v", node)
				}
			}
			if owner == "" {
				t.Fatal("missing run owner")
			}
			got := map[site]int{}
			for _, edge := range result.Edges {
				if edge.From != owner || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) || edge.Line < 4 || edge.Line > 9 {
					continue
				}
				key := site{edge.Kind, edge.Line, edge.SourceCol}
				dynamic, expected := want[key]
				if !expected {
					t.Errorf("unexpected field access: %#v", edge)
					continue
				}
				got[key]++
				if edge.SourceFile != "dynamic-field.ts" {
					t.Errorf("wrong source file: %#v", edge)
				}
				if dynamic {
					target := basetypes.ToNodeFromID(edge.To)
					if !basetypes.IsUnresolvedTarget(edge.To) || target.NodeKind != basetypes.KindField || target.Name != "[key]" || target.TypeName != "Box" || edge.Meta[basetypes.MetaDynKey] != "key" || edge.Meta[basetypes.MetaDynamicKeyKind] != string(basetypes.DynamicKeyUnknown) {
						t.Errorf("dynamic target or evidence: %#v", edge)
					}
				} else if edge.To != fieldID {
					t.Errorf("literal key did not resolve to Box.x: %#v", edge)
				}
			}
			for key := range want {
				if got[key] != 1 {
					t.Errorf("field site %#v count = %d, want 1", key, got[key])
				}
			}
		})
	}
}

// TestTSDynamicFieldInsideClosure keeps an unknown computed write on its arrow owner.
func TestTSDynamicFieldInsideClosure(t *testing.T) {
	const source = `class Box {
 x = 0;
 run(key: string) {
  const task = () => { this[key]++; };
  return task;
 }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.options).Extract("dynamic-closure.ts", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure, method := "", ""
			for _, node := range result.Nodes {
				switch {
				case node.Kind == basetypes.KindClosure:
					closure = node.ID
				case node.Kind == basetypes.KindMethod && node.Name == "run":
					method = node.ID
				case node.Kind == basetypes.KindField && node.Name == "[key]":
					t.Fatalf("dynamic key materialized: %#v", node)
				}
			}
			if closure == "" || method == "" {
				t.Fatalf("missing callable identities: closure=%q method=%q", closure, method)
			}
			counts := map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) || edge.Line != 4 {
					continue
				}
				if edge.From == method {
					t.Errorf("dynamic access leaked to method: %#v", edge)
				}
				if edge.From != closure || edge.SourceCol != 24 || edge.Meta[basetypes.MetaDynKey] != "key" || !basetypes.IsUnresolvedTarget(edge.To) {
					t.Errorf("wrong closure access: %#v", edge)
				}
				counts[edge.Kind]++
			}
			if counts[basetypes.EdgeReads] != 1 || counts[basetypes.EdgeWrites] != 1 {
				t.Errorf("closure access counts = %#v", counts)
			}
		})
	}
}
