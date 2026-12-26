package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/cpp"
)

type callableReturnHandler struct{ NodeHandler }

// SourceBindingSyntax supplies isolated C++ return-slot grammar.
func (callableReturnHandler) SourceBindingSyntax() SourceBindingSyntax {
	return SourceBindingSyntax{Returns: []string{"return_statement"}}
}

// SourceCallableSyntax supplies isolated callable boundaries.
func (callableReturnHandler) SourceCallableSyntax() []string {
	return []string{"function_definition", "lambda_expression"}
}

// TestReturnedCallableLiteral retains the literal rather than entering its body.
func TestReturnedCallableLiteral(t *testing.T) {
	source := []byte("int run() { return [](int value) { return value; }; }")
	parser := tsitter.NewParser()
	defer parser.Close()
	require.NoError(t, parser.SetLanguage(grammar.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	defer tree.Close()
	root := tree.RootNode()
	facts := basetypes.BuildSyntaxFacts(nil, source, root)
	literal := facts.Nodes("lambda_expression")[0]
	owner := &basetypes.Node{ID: "owner", Kind: basetypes.KindFunction, StartLine: 1, StartCol: 5}
	closure := &basetypes.Node{ID: "closure", Kind: basetypes.KindClosure, StartLine: 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(literal.StartPoint().Column)}
	closure.EndLine = basetypes.SourceLineFromTreeSitterRow(literal.EndPoint().Row)
	closure.EndCol = basetypes.SourceColumnFromTreeSitterColumn(literal.EndPoint().Column)
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{owner, closure}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: root, Result: result})
	ctx := &basetypes.HandlerCtx{}
	emitReturnedCallableValues(callableReturnHandler{}, source, em, ctx, true)
	require.Len(t, result.Edges, 1)
	require.Equal(t, closure.ID, result.Edges[0].From)
	result = &basetypes.ExtractionResult{Nodes: []*basetypes.Node{owner, closure}}
	em = tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: root, Result: result})
	closure.EndCol--
	emitReturnedCallableValues(callableReturnHandler{}, source, em, ctx, true)
	require.Empty(t, result.Edges)
}
