package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustCallResultDoesNotAliasItsArgument verifies call arguments do not become local return values.
func TestRustCallResultDoesNotAliasItsArgument(t *testing.T) {
	const source = `fn source(value: i32) -> i32 { value }
fn run(input: i32) { let output = source(input); }
`
	result, err := NewRustExtractor().Extract("call_result.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID, outputID, sourceID := "", "", ""
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindParam && node.Name == "input":
			inputID = node.ID
		case node.Kind == basetypes.KindLocal && node.Name == "output":
			outputID = node.ID
		case node.Kind == basetypes.KindFunction && node.Name == "source":
			sourceID = node.ID
		}
	}
	if inputID == "" || outputID == "" || sourceID == "" {
		t.Fatalf("input=%q output=%q source=%q", inputID, outputID, sourceID)
	}
	hasCallResult := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == inputID && edge.To == outputID {
			t.Fatalf("call argument incorrectly flowed into result local: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == sourceID && edge.To == outputID {
			hasCallResult = true
		}
	}
	if !hasCallResult {
		t.Fatal("missing source call-result edge")
	}
}

// TestRustBaseFlowKeepsWrappedCallResult verifies default flow preserves wrapped call results.
func TestRustBaseFlowKeepsWrappedCallResult(t *testing.T) {
	const source = `fn source(value: i32) -> i32 { value }
fn run(input: i32) { let output = (source(input)); }
`
	result, err := NewRustExtractor().Extract("wrapped_call_result.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	sourceID, outputID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "source" {
			sourceID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			outputID = node.ID
		}
	}
	if sourceID == "" || outputID == "" {
		t.Fatalf("source=%q output=%q", sourceID, outputID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == sourceID && edge.To == outputID {
			return
		}
	}
	t.Fatal("missing wrapped call-result edge")
}
