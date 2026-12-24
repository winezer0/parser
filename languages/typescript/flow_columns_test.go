package typescript

import (
	"testing"

	"github.com/winezer0/parser/tsitter"
)

// TestFlowEmissionRejectsMissingSourceNode keeps unknown AST inputs from acquiring fake positions.
func TestFlowEmissionRejectsMissingSourceNode(t *testing.T) {
	w := &tsFlowWalker{}
	w.emitTSAssignment("input", "target", nil)
	w.emitReturnSource("input", "value_flow", nil)
	w.handleReturnExpression(nil)
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(NewTSHandler().Grammar()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	w.emitReturnSource("", "value_flow", tree.RootNode())
}
