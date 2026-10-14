package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaConstructedReceiverFieldRead keeps the receiver type from the AST constructor.
func TestJavaConstructedReceiverFieldRead(t *testing.T) {
	source := []byte("class Box { int x; }\nclass Use { int run() { return new Box().x; } }\n")
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("constructed_field.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID, ownerID string
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindField && n.Name == "x" && n.TypeName == "Box" {
					fieldID = n.ID
				}
				if n.Kind == basetypes.KindMethod && n.Name == "run" {
					ownerID = n.ID
				}
			}
			if fieldID == "" || ownerID == "" {
				t.Fatalf("missing field or owner: %q %q", fieldID, ownerID)
			}
			count := 0
			for _, e := range result.Edges {
				if e.Kind == basetypes.EdgeReads && e.Line == 2 && e.From == ownerID && e.To == fieldID {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("constructed field reads = %d, want 1", count)
			}
		})
	}
}

// TestJavaConstructedReceiverArgument uses the constructed field as a Full-only source.
func TestJavaConstructedReceiverArgument(t *testing.T) {
	source := []byte("class Box { int x; }\nclass Other { int x; }\nclass Use { void sink(int v) {} void run() { sink(new Box().x); } }\n")
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(opts).Extract("constructed_argument.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var boxField, otherField string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "x" {
			if n.TypeName == "Box" {
				boxField = n.ID
			}
			if n.TypeName == "Other" {
				otherField = n.ID
			}
		}
	}
	if boxField == "" || otherField == "" {
		t.Fatalf("missing fields: %q %q", boxField, otherField)
	}
	good := 0
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeArgOf || e.Line != 3 {
			continue
		}
		if e.From == otherField {
			t.Fatal("argument sourced from wrong class field")
		}
		if e.From == boxField && basetypes.ToNodeFromID(e.To).Name == "sink" {
			good++
		}
	}
	if good != 1 {
		t.Fatalf("Box.x argument edges = %d, want 1", good)
	}
}
