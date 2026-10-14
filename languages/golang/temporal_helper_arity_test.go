package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoTemporalParameterizedHelperStaysUnknown prevents dynamic helper arguments from becoming name evidence.
func TestGoTemporalParameterizedHelperStaysUnknown(t *testing.T) {
	const source = `package sample
import "go.temporal.io/sdk/workflow"
func chooseName(input string) string { return input }
func run(ctx any, dynamic string) {
	name := chooseName(dynamic)
	workflow.ExecuteActivity(ctx, name)
}`
	result, err := NewGoExtractor().Extract("temporal-helper-arity.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaTemporalKind] != "activity" {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalNameOrigin] != nil {
			t.Fatalf("parameterized helper became confirmed name evidence: %v", edge.Meta)
		}
		return
	}
	t.Fatal("missing Temporal activity dispatch")
}
