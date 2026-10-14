package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonTupleAssignmentWritesFields verifies both destructured targets are writes.
func TestPythonTupleAssignmentWritesFields(t *testing.T) {
	const source = "class Pair:\n    def update(self):\n        self.left, self.right = 1, 2\n"
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	}
	structural := pipeline.DefaultExtractOptions()
	structural.DisabledStages = map[pipeline.StageID]bool{
		pipeline.StageBaseValueFlow: true,
		pipeline.StageFullValueFlow: true,
	}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"structural", structural})
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"full_only", fullOnly})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("unpacking.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "update" {
					owner = node.ID
				}
			}
			if owner == "" {
				t.Fatal("missing update method")
			}
			counts := map[string]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.From != owner || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites || edge.Line != 3 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.NodeKind != basetypes.KindField || target.TypeName != "Pair" {
					t.Errorf("field target=%#v", target)
					continue
				}
				columns := map[string]int{"left": 9, "right": 20}
				if edge.SourceCol != columns[target.Name] {
					t.Errorf("%s column=%d, want %d", target.Name, edge.SourceCol, columns[target.Name])
				}
				if counts[target.Name] == nil {
					counts[target.Name] = make(map[basetypes.EdgeKind]int)
				}
				counts[target.Name][edge.Kind]++
			}
			for _, name := range []string{"left", "right"} {
				if counts[name][basetypes.EdgeWrites] != 1 || counts[name][basetypes.EdgeReads] != 0 {
					t.Errorf("%s access counts=%v", name, counts[name])
				}
			}
		})
	}
}

// TestPythonNestedUnpackingReadsReceiverAndWritesFinalFields checks nested access direction.
func TestPythonNestedUnpackingReadsReceiverAndWritesFinalFields(t *testing.T) {
	const source = "class Pair:\n    def update(self):\n        [self.inner.value, self.right] = [1, 2]\n"
	result, err := NewPythonExtractor().Extract("nested_unpacking.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]basetypes.EdgeKind{"inner": basetypes.EdgeReads, "value": basetypes.EdgeWrites, "right": basetypes.EdgeWrites}
	seen := make(map[string]map[basetypes.EdgeKind]int)
	for _, edge := range result.Edges {
		if edge.Line != 3 || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; !ok {
			continue
		}
		if seen[name] == nil {
			seen[name] = make(map[basetypes.EdgeKind]int)
		}
		seen[name][edge.Kind]++
	}
	for name, kind := range want {
		if seen[name][kind] != 1 || len(seen[name]) != 1 {
			t.Errorf("%s access=%v, want one %s", name, seen[name], kind)
		}
	}
}

// TestPythonForUnpackingWritesFields verifies loop targets are assignments.
func TestPythonForUnpackingWritesFields(t *testing.T) {
	const source = "class Pair:\n    def update(self):\n        for self.left, self.right in [(1, 2)]:\n            pass\n"
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"full_only", fullOnly})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("for_unpacking.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]map[basetypes.EdgeKind]int)
			for _, edge := range result.Edges {
				if edge.Line != 3 || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				name := basetypes.ToNodeFromID(edge.To).Name
				if name != "left" && name != "right" {
					continue
				}
				columns := map[string]int{"left": 13, "right": 24}
				if edge.SourceCol != columns[name] {
					t.Errorf("%s column=%d, want %d", name, edge.SourceCol, columns[name])
				}
				if seen[name] == nil {
					seen[name] = make(map[basetypes.EdgeKind]int)
				}
				seen[name][edge.Kind]++
			}
			for _, name := range []string{"left", "right"} {
				if seen[name][basetypes.EdgeWrites] != 1 || seen[name][basetypes.EdgeReads] != 0 {
					t.Errorf("%s access=%v, want one write", name, seen[name])
				}
			}
		})
	}
}
