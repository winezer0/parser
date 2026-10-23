package c_lang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCIndirectSlotsNeverSelectHomonymousFunctions distinguishes pointer syntax from direct source calls.
func TestCIndirectSlotsNeverSelectHomonymousFunctions(t *testing.T) {
	source := []byte(`int choose(int value){return value;} int run(int (*choose)(int)){return (*choose)(1);}`)
	result, err := NewCExtractor().Extract("slots.c", source, nil)
	require.NoError(t, err)
	var call *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			call = edge
		}
	}
	require.NotNil(t, call)
	require.Equal(t, "choose", call.Meta[basetypes.MetaLexicalName])
	require.Equal(t, basetypes.LexicalUnknown, call.Meta[basetypes.MetaLexicalState])
	require.True(t, basetypes.IsUnresolvedTarget(call.To))
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "choose" {
			require.Equal(t, "1:52", node.Meta[basetypes.MetaLexicalDeclaration])
			require.Equal(t, 52, node.StartCol)
		}
	}
}

// TestCSameLineCallableFlowUsesExactOwners checks prototype, definition, and neighboring callsite identity.
func TestCSameLineCallableFlowUsesExactOwners(t *testing.T) {
	source := []byte(`int target(int value);int target(int value){return value;}int left(int input){return target(input);}int right(int input){return target(input);}`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("owners.c", source, nil)
		require.NoError(t, err)
		owners := map[string]*basetypes.Edge{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls {
				owners[edge.From] = edge
			}
		}
		require.Len(t, owners, 2)
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo {
				continue
			}
			owner, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
			call := owners[owner]
			require.NotNil(t, call)
			require.Equal(t, call.SourceCol, edge.SourceCol)
			require.Equal(t, call.Line, edge.Line)
			require.Equal(t, call.To, edge.Meta[basetypes.MetaCalleeTarget])
		}
	}
}

// TestCAmbiguousFieldProjectionRejectsBothIndexPaths prevents source-order-dependent field dispatch.
func TestCAmbiguousFieldProjectionRejectsBothIndexPaths(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			left := &basetypes.Node{ID: "left", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "Slot"}}
			right := &basetypes.Node{ID: "right", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "Slot"}}
			nodes := []*basetypes.Node{left, right}
			if reverse {
				nodes[0], nodes[1] = nodes[1], nodes[0]
			}
			result := &basetypes.ExtractionResult{Nodes: nodes}
			if indexed {
				result.FileFactIndex = basetypes.BuildFileFactIndex(result)
			}
			require.Empty(t, (&CHandler{}).cResolveFieldID("Slot", "value", result))
		}
	}
}

// TestCUnprovableFieldAndUnnamedFormal keeps unknown receiver dispatch separate from parameter numbering.
func TestCUnprovableFieldAndUnnamedFormal(t *testing.T) {
	result, err := NewCExtractor().Extract("unknown.c", []byte(`int target(int, int value);int run(void){return missing->field;}`), nil)
	require.NoError(t, err)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "value" {
			require.Equal(t, 2, node.Meta[basetypes.MetaPosition])
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads {
			require.True(t, basetypes.IsUnresolvedTarget(edge.To))
			require.Equal(t, "missing", edge.Meta[basetypes.MetaLexicalName])
		}
	}
	result.Nodes = append(result.Nodes, &basetypes.Node{ID: "one", Kind: basetypes.KindType, Name: "Slot"}, &basetypes.Node{ID: "two", Kind: basetypes.KindType, Name: "Slot"})
	require.Empty(t, (&CHandler{}).cResolveFieldID("Slot", "field", result))
}

// TestCSharedAuthorityRejectsMissingSourceProjection verifies conservative adapter error boundaries.
func TestCSharedAuthorityRejectsMissingSourceProjection(t *testing.T) {
	require.Empty(t, cDeclarationKey(nil))
	require.Empty(t, cBuildFunctionBodies(nil, nil).Order)
	_, unknown := cCallBinding(nil, nil, "target")
	require.Equal(t, basetypes.LexicalUnknown, unknown[basetypes.MetaLexicalState])
	source := []byte(`int target(void);int run(void){return target();}`)
	result, err := NewCExtractor().Extract("projection.c", source, nil)
	require.NoError(t, err)
	root := parseCSyntaxFixture(t, source)
	call := collectCSyntaxNodes(root, "call_expression")[0]
	result.Nodes = nil
	_, missing := cCallBinding(result, call, "target")
	require.Equal(t, basetypes.LexicalUnknown, missing[basetypes.MetaLexicalState])
}
