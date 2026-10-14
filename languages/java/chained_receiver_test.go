package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaChainedFieldReceiver resolves each declared receiver hop.
func TestJavaChainedFieldReceiver(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Holder { Box box; }
class Use {
  void sink(int value) {}
  void run(Holder h) { sink(h.box.x); h.box.send(); }
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	if fullOnly.DisabledStages == nil {
		fullOnly.DisabledStages = map[pipeline.StageID]bool{}
	}
	fullOnly.DisabledStages[pipeline.StageBaseValueFlow] = true
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full-only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("chain.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var boxID, runID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
					boxID = node.ID
				}
				if node.Kind == basetypes.KindMethod && node.Name == "run" {
					runID = node.ID
				}
			}
			if boxID == "" || runID == "" {
				t.Fatalf("missing nodes: Box.x=%q run=%q", boxID, runID)
			}
			reads, args, calls := 0, 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 5 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads && edge.From == runID && edge.To == boxID {
					reads++
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.From == boxID {
					args++
				}
				if edge.Kind == basetypes.EdgeCalls && edge.From == runID && basetypes.ToNodeFromID(edge.To).Name == "send" {
					calls++
					if edge.Meta[basetypes.MetaReceiverType] != "Box" {
						t.Errorf("chain call receiver = %#v, want Box", edge.Meta)
					}
				}
			}
			if reads != 1 {
				t.Errorf("reads of Box.x = %d, want 1", reads)
			}
			if mode.name != "default" && args != 1 {
				t.Errorf("arg_of from Box.x = %d, want 1", args)
			}
			if calls != 1 {
				t.Errorf("send calls = %d, want 1", calls)
			}
		})
	}
}

// TestJavaUnknownChainedReceiverDoesNotBorrowFieldType rejects an unproven chain.
func TestJavaUnknownChainedReceiverDoesNotBorrowFieldType(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Holder { External box; }
class Use { void sink(int value) {} void run(Holder h) { sink(h.box.x); h.box.send(); } }`)
	result, err := NewJavaExtractor().Extract("unknown_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Line != 3 {
			continue
		}
		if edge.Kind == basetypes.EdgeReads && basetypes.ToNodeFromID(edge.To).Name == "x" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			t.Errorf("unproven h.box.x resolved to Box.x: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			t.Errorf("unproven h.box.send resolved to Box: %#v", edge)
		}
	}
}

// TestJavaThisChainedReceiver follows a declared member from this to the final field.
func TestJavaThisChainedReceiver(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Holder { Box box; }
class Use {
  Holder holder;
  void sink(int value) {}
  void run() { sink(this.holder.box.x); this.holder.box.send(); }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("this_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID, ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
			fieldID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if fieldID == "" || ownerID == "" {
		t.Fatalf("missing field or method: %q %q", fieldID, ownerID)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 6 {
			continue
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == fieldID {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == fieldID {
			args++
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			calls++
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Errorf("this chain reads=%d args=%d calls=%d", reads, args, calls)
	}
}

// TestJavaConstructedChainedReceiver follows fields on a constructed root.
func TestJavaConstructedChainedReceiver(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Holder { Box box; }
class Use {
  void sink(int value) {}
  void run() { sink(new Holder().box.x); new Holder().box.send(); }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("constructed_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID, ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
			fieldID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if fieldID == "" || ownerID == "" {
		t.Fatalf("missing field or method: %q %q", fieldID, ownerID)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 5 {
			continue
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == fieldID {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == fieldID {
			args++
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			calls++
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Errorf("constructed chain reads=%d args=%d calls=%d", reads, args, calls)
	}
}
