package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpFullOnlyConditionalReturnKeepsBothSources checks ternary branches.
func TestCSharpFullOnlyConditionalReturnKeepsBothSources(t *testing.T) {
	const source = `class Picker {
    int Choose(bool flag, int left, int right) { return flag ? left : right; }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("Picker.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Choose" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && (node.Name == "left" || node.Name == "right" || node.Name == "flag") {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] {
		t.Fatalf("conditional return sources=%v", seen)
	}
	if seen[params["flag"]] {
		t.Fatal("branch condition was emitted as a return value")
	}
}

// TestCSharpFullOnlyInterpolatedReturnKeepsBothSources checks interpolation value flow.
func TestCSharpFullOnlyInterpolatedReturnKeepsBothSources(t *testing.T) {
	const source = `class Formatter {
    string Format(string left, string right) { return $"{left}:{right}"; }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("Formatter.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Format" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && (node.Name == "left" || node.Name == "right") {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] {
		t.Fatalf("interpolated return sources=%v", seen)
	}
}
