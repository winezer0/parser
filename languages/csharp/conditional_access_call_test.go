package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpConditionalAccessResolvesMethodCall checks nullable receiver method calls.
func TestCSharpConditionalAccessResolvesMethodCall(t *testing.T) {
	const source = `class Profile {
    public int Ping(int value) { return value; }
}
class Service {
    int Run(Profile? profile, int value) { return profile?.Ping(value) ?? 0; }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("conditional_call.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		owner, method := "", ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindMethod && node.Name == "Run" {
				owner = node.ID
			}
			if node.Kind == basetypes.KindMethod && node.Name == "Ping" {
				method = node.ID
			}
		}
		if owner == "" || method == "" {
			t.Fatalf("owner=%q method=%q", owner, method)
		}
		callFound := false
		for _, edge := range result.Edges {
			if edge.Line != 5 || edge.From != owner {
				continue
			}
			if edge.Kind == basetypes.EdgeCalls {
				callFound = true
				if edge.To != method || edge.Meta[basetypes.MetaReceiverType] != "Profile" {
					t.Fatalf("conditional call=%#v, want target=%q receiver=Profile", edge, method)
				}
			}
			if edge.Kind == basetypes.EdgeReads && basetypes.ToNodeFromID(edge.To).Name == "Ping" {
				t.Fatalf("conditional method emitted a field read: %#v", edge)
			}
		}
		if !callFound {
			t.Fatal("missing Profile?.Ping call")
		}
	}
}

// TestCSharpConditionalAccessPreservesFullOnlyFlow checks conditional calls without BaseValueFlow.
func TestCSharpConditionalAccessPreservesFullOnlyFlow(t *testing.T) {
	const source = `class Profile {
    public int Ping(int value) { return value; }
}
class Service {
    int Run(Profile? profile, int value) { int output = profile?.Ping(value); return output; }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("conditional_call_flow.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var valueID, outputID, pingID string
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindParam && node.Name == "value":
			valueID = node.ID
		case node.Kind == basetypes.KindLocal && node.Name == "output":
			outputID = node.ID
		case node.Kind == basetypes.KindMethod && node.Name == "Ping":
			pingID = node.ID
		}
	}
	if valueID == "" || outputID == "" || pingID == "" {
		t.Fatalf("value=%q output=%q ping=%q", valueID, outputID, pingID)
	}
	var argFound, resultFound bool
	for _, edge := range result.Edges {
		if edge.Line != 5 {
			continue
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == valueID && edge.To == pingID && edge.Meta[basetypes.MetaArgIndex] == 1 {
			argFound = true
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == pingID && edge.To == outputID {
			resultFound = true
		}
	}
	if !argFound || !resultFound {
		t.Fatalf("arg_of=%t returns_to=%t, want both conditional call facts", argFound, resultFound)
	}
}
