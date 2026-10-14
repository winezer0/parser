package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyAssignmentAndReturnKeepsSource checks direct value flow.
func TestRustFullOnlyAssignmentAndReturnKeepsSource(t *testing.T) {
	src := []byte(`fn run(value: i32) -> i32 { let copy = value; return copy; }`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("Assign.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	param, local, function := "", "", ""
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindParam && node.Name == "value":
			param = node.ID
		case node.Kind == basetypes.KindLocal && node.Name == "copy":
			local = node.ID
		case node.Kind == basetypes.KindFunction && node.Name == "run":
			function = node.ID
		}
	}
	if param == "" || local == "" || function == "" {
		t.Fatalf("nodes param=%q local=%q function=%q", param, local, function)
	}
	flows := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow {
			flows[edge.From+":"+edge.To] = true
		}
	}
	if !flows[param+":"+local] || !flows[local+":"+function] {
		t.Fatalf("flows=%v", flows)
	}
}

// TestRustScopedConstDoesNotAliasLocal rejects a matching final path segment.
func TestRustScopedConstDoesNotAliasLocal(t *testing.T) {
	src := []byte(`fn run() { let value = 1; let copy = Module::value; }`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("Scoped.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal {
			locals[node.Name] = node.ID
		}
	}
	if locals["value"] == "" || locals["copy"] == "" {
		t.Fatalf("locals=%v", locals)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == locals["value"] && edge.To == locals["copy"] {
			t.Fatalf("scoped constant aliased local: %+v", edge)
		}
	}
}
