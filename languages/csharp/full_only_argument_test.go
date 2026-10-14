package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpFullOnlyPreservesSimpleArgument checks independent full flow.
func TestCSharpFullOnlyPreservesSimpleArgument(t *testing.T) {
	const source = `class Service {
    void Sink(int value) {}
    void Run(int input) { Sink(input); }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("full-only.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			paramID = node.ID
		}
	}
	if paramID == "" {
		t.Fatal("missing input parameter")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == paramID && edge.Meta[basetypes.MetaArgIndex] == 1 {
			return
		}
	}
	t.Fatal("missing full-only arg_of from input")
}

// TestCSharpFullOnlyPreservesCallResult checks independent return flow.
func TestCSharpFullOnlyPreservesCallResult(t *testing.T) {
	const source = `class Service {
    int Produce() { return 1; }
    void Run() { int output = Produce(); }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("full-result.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	localID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			localID = node.ID
		}
	}
	if localID == "" {
		t.Fatal("missing output local")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == localID && edge.Line == 3 {
			return
		}
	}
	t.Fatal("missing full-only returns_to for Produce")
}

// TestCSharpFullOnlyPreservesNamedArgument checks named argument source selection.
func TestCSharpFullOnlyPreservesNamedArgument(t *testing.T) {
	const source = `class Service {
    void Sink(int amount) {}
    void Run(int input) { Sink(amount: input); }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("full-only-named.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var inputID, sinkID string
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindParam && node.Name == "input":
			inputID = node.ID
		case node.Kind == basetypes.KindMethod && node.Name == "Sink":
			sinkID = node.ID
		}
	}
	if inputID == "" || sinkID == "" {
		t.Fatalf("input=%q sink=%q", inputID, sinkID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && edge.To == sinkID && edge.Meta[basetypes.MetaArgIndex] == 1 {
			return
		}
	}
	t.Fatal("missing full-only arg_of for named input")
}
