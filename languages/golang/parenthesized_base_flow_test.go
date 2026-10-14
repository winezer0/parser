package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoBaseFlowPreservesParenthesizedIdentifier verifies bounded base flow unwraps parentheses.
func TestGoBaseFlowPreservesParenthesizedIdentifier(t *testing.T) {
	const source = `package sample

func run(input int) int {
	output := (input)
	return output
}
`
	result, err := NewGoExtractor().Extract("parenthesized.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID, outputID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			outputID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == inputID && edge.To == outputID {
			return
		}
	}
	t.Fatalf("missing parenthesized value flow input=%q output=%q", inputID, outputID)
}
