package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyFieldWriteUsesDeclaredTarget checks flow and structural field facts.
func TestRustFullOnlyFieldWriteUsesDeclaredTarget(t *testing.T) {
	src := []byte(`struct Box { value: i32 }
fn run(mut box_value: Box, input: i32) { box_value.value = input; }
`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(opts).Extract("field_write.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldID := ""
	ownerID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fieldID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if fieldID == "" || ownerID == "" {
		t.Fatalf("field=%q owner=%q", fieldID, ownerID)
	}
	count := 0
	targets := []string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == ownerID && edge.Line == 2 {
			targets = append(targets, edge.To)
			count++
		}
	}
	if count != 1 || targets[0] != fieldID {
		t.Fatalf("write targets=%v, want [%q]", targets, fieldID)
	}
}

// TestRustParameterTypeYieldsToLocalShadow checks declaration order at field writes.
func TestRustParameterTypeYieldsToLocalShadow(t *testing.T) {
	src := []byte(`struct Alpha { value: i32 } struct Beta { value: i32 }
fn run(mut item: Alpha) { item.value = 1; let mut item: Beta = todo!(); item.value = 2; }
`)
	result, err := NewRustExtractor().Extract("param_shadow.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fields[node.TypeName] = node.ID
		}
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.Line == 2 {
			seen[edge.To] = true
		}
	}
	if fields["Alpha"] == "" || fields["Beta"] == "" || !seen[fields["Alpha"]] || !seen[fields["Beta"]] || len(seen) != 2 {
		t.Fatalf("field targets=%v fields=%v", seen, fields)
	}
}

// TestRustAssignmentReadsRightField checks both sides of a field assignment.
func TestRustAssignmentReadsRightField(t *testing.T) {
	src := []byte(`struct Pair { source: i32, target: i32 }
fn copy(mut pair: Pair) { pair.target = pair.source; }
`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(tc.opts).Extract("assignment.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			owner := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField {
					fields[node.Name] = node.ID
				}
				if node.Kind == basetypes.KindFunction && node.Name == "copy" {
					owner = node.ID
				}
			}
			if owner == "" || fields["source"] == "" || fields["target"] == "" {
				t.Fatalf("owner=%q fields=%v", owner, fields)
			}
			reads, writes := 0, 0
			for _, edge := range result.Edges {
				if edge.From != owner || edge.Line != 2 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads {
					if edge.To != fields["source"] {
						t.Fatalf("unexpected read target %q", edge.To)
					}
					reads++
				}
				if edge.Kind == basetypes.EdgeWrites {
					if edge.To != fields["target"] {
						t.Fatalf("unexpected write target %q", edge.To)
					}
					writes++
				}
			}
			if reads != 1 || writes != 1 {
				t.Fatalf("reads=%d writes=%d, want 1 each", reads, writes)
			}
		})
	}
}
