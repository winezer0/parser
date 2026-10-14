package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSSameNameClassesKeepFieldReadsScoped checks exact this-field endpoints.
func TestTSSameNameClassesKeepFieldReadsScoped(t *testing.T) {
	src := []byte(`function first() {
  class Box {
    value = 1;
    read() { return this.value; }
  }
}
function second() {
  class Box {
    value = 2;
    read() { return this.value; }
  }
}`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("scoped-fields.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "value" {
					fields[node.StartLine] = node.ID
				}
			}
			if len(fields) != 2 {
				t.Fatalf("field declarations=%v", fields)
			}
			want := map[int]string{4: fields[3], 10: fields[9]}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || want[edge.Line] == "" {
					continue
				}
				if edge.To != want[edge.Line] {
					t.Fatalf("line %d reads %s, want %s", edge.Line, edge.To, want[edge.Line])
				}
				delete(want, edge.Line)
			}
			if len(want) != 0 {
				t.Fatalf("missing exact field reads: %v", want)
			}
		})
	}
}

// TestTSSameNameClassArrowsKeepFieldReadsScoped checks lexical this inside arrows.
func TestTSSameNameClassArrowsKeepFieldReadsScoped(t *testing.T) {
	src := []byte(`function first() {
  class Box {
    value = 1;
    read() { return () => this.value; }
  }
}
function second() {
  class Box {
    value = 2;
    read() { return () => this.value; }
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("scoped-arrows.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fields[node.StartLine] = node.ID
		}
	}
	want := map[int]string{4: fields[3], 10: fields[9]}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || want[edge.Line] == "" {
			continue
		}
		if edge.To != want[edge.Line] {
			t.Fatalf("arrow line %d reads %s, want %s", edge.Line, edge.To, want[edge.Line])
		}
		delete(want, edge.Line)
	}
	if len(want) != 0 {
		t.Fatalf("missing arrow field reads: %v", want)
	}
}

// TestTSNestedFunctionArrowDoesNotInheritClassThis checks the dynamic-this boundary.
func TestTSNestedFunctionArrowDoesNotInheritClassThis(t *testing.T) {
	src := []byte(`class Box {
  value = 1;
  read() {
    function inner() { return () => this.value; }
    return inner();
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("dynamic-this.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing field")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 4 && edge.To == fieldID {
			t.Fatal("arrow inside ordinary function inherited the class this")
		}
	}
}
