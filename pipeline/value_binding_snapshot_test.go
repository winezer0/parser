package pipeline_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// removeHistoricalGraphExtensions isolates legacy migrations from independently gated graph extensions.
func removeHistoricalGraphExtensions(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	removeCallOccurrenceExtensions(t, result)
	removeEmptyCallableEventExtensions(t, result)
	removed := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessBind {
			continue
		}
		object, ok := node.Meta[basetypes.MetaMemoryLocation].(string)
		require.True(t, ok)
		allocation := result.NodeByID(object)
		require.NotNil(t, allocation)
		require.Equal(t, "$allocation", allocation.Name)
		require.Equal(t, node.Meta[basetypes.MetaCallerCallable], allocation.Meta[basetypes.MetaCallerCallable])
		removed[node.ID], removed[object] = true, true
	}
	nodes := make([]*basetypes.Node, 0, len(result.Nodes))
	for _, node := range result.Nodes {
		if !removed[node.ID] {
			nodes = append(nodes, node)
		}
	}
	result.Nodes = nodes
	for _, edge := range result.Edges {
		require.False(t, removed[edge.From] || removed[edge.To], "historical fixtures must retain all original edges")
		if basetypes.ToNodeFromID(edge.From).Language == basetypes.LanguageKotlin && edge.Kind == basetypes.EdgeArgOf {
			require.NotNil(t, edge.ArgCount)
			edge.ArgCount = nil // Kotlin argument facts now retain the call arity.
			delete(edge.Meta, basetypes.MetaCallerCallable)
			delete(edge.Meta, basetypes.MetaCalleeTarget)
		}
		if basetypes.ToNodeFromID(edge.From).Language == basetypes.LanguageKotlin && edge.Kind == basetypes.EdgeValueFlow {
			if owner, exists := edge.Meta[basetypes.MetaCallerCallable]; exists {
				require.NotEmpty(t, owner)
				delete(edge.Meta, basetypes.MetaCallerCallable)
			}
		}
	}
}

// projectLegacyLocalFlow restores provisional endpoint annotations for a historical local assignment.
func projectLegacyLocalFlow(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	flows := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		from, to := result.NodeByID(edge.From), result.NodeByID(edge.To)
		if from == nil || to == nil || from.Kind != basetypes.KindConstant || to.Kind != basetypes.KindLocal {
			continue
		}
		require.Equal(t, "1", from.Name)
		require.Equal(t, "value", to.Name)
		require.Equal(t, basetypes.OriginASTInferred, edge.Origin)
		require.False(t, edge.HasUnresolvedTarget())
		require.NotContains(t, edge.Meta, basetypes.MetaResolverReason)
		require.NotContains(t, edge.Meta, basetypes.MetaSynthetic)
		if edge.Meta == nil {
			edge.Meta = make(map[string]any)
		}
		edge.Meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonUnresolvedTarget
		edge.Meta[basetypes.MetaSynthetic] = true
		flows++
	}
	require.Equal(t, 1, flows)
}

// removeCallOccurrenceExtensions keeps historical graph digests independent of newer call identity fields.
func removeCallOccurrenceExtensions(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	for _, edge := range result.Edges {
		if _, exists := edge.Meta[basetypes.MetaCallSourceSpan]; exists {
			require.Equal(t, basetypes.EdgeCalls, edge.Kind)
			_, valid := basetypes.CallSourceSpanFromMeta(edge.Meta)
			require.True(t, valid, "source occurrence metadata must be valid before historical projection")
			delete(edge.Meta, basetypes.MetaCallSourceSpan)
		}
		delete(edge.Meta, basetypes.MetaOccurrenceID)
		delete(edge.Meta, basetypes.MetaOccurrenceOrdinal)
	}
}

// removeEmptyCallableEventExtensions attributes historical digest changes to the added zero-position wire field.
func removeEmptyCallableEventExtensions(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	for _, node := range result.Nodes {
		wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string)
		if !ok {
			continue
		}
		var facts basetypes.LexicalSnapshot
		require.NoError(t, json.Unmarshal([]byte(wire), &facts))
		for _, binding := range facts.Bindings {
			for _, event := range binding.Events {
				require.Equal(t, basetypes.LexicalPosition{}, event.CallableDeclaration, "historical fixtures contain no callable assignment")
			}
		}
		node.Meta[basetypes.MetaLexicalSnapshot] = strings.ReplaceAll(wire, `,"callable_declaration":{"line":0,"column":0}`, "")
	}
}
