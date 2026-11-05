package basetypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAddValueFlowDiagnostic preserves decoded metadata, identity and corruption signals.
func TestAddValueFlowDiagnostic(t *testing.T) {
	diagnostic := StageDiagnostic{Code: GapOpaqueValueFlow, FilePath: "flow.go", Symbol: "owner", NodeID: "result", Line: 3, Column: 5, Count: 1}
	require.NoError(t, AddValueFlowDiagnostic(nil, diagnostic))
	for _, serialized := range []bool{false, true} {
		t.Run(map[bool]string{false: "native", true: "serialized"}[serialized], func(t *testing.T) {
			node := &Node{}
			require.NoError(t, AddValueFlowDiagnostic(node, diagnostic))
			if serialized {
				encoded, err := json.Marshal(node)
				require.NoError(t, err)
				require.NoError(t, json.Unmarshal(encoded, node))
			}
			require.NoError(t, AddValueFlowDiagnostic(node, diagnostic))
			got, err := ValueFlowDiagnostics(node)
			require.NoError(t, err)
			require.Equal(t, []StageDiagnostic{diagnostic}, got)
			require.Equal(t, []string{GapOpaqueValueFlow}, ValueFlowGapCodes(node))
		})
	}
	node := &Node{Meta: map[string]any{MetaValueFlowDiagnostics: "corrupt"}}
	require.Error(t, AddValueFlowDiagnostic(node, diagnostic))
	require.Equal(t, "corrupt", node.Meta[MetaValueFlowDiagnostics])
}

// TestValueFlowCompleteness preserves deduplicated loss codes through graph serialization.
func TestValueFlowCompleteness(t *testing.T) {
	PersistValueFlowCompleteness(nil)
	require.Nil(t, ValueFlowGapCodes(nil))
	result := &ExtractionResult{Nodes: []*Node{{ID: "value"}}}
	PersistValueFlowCompleteness(result)
	require.Nil(t, ValueFlowGapCodes(result.Nodes[0]))
	result.Quality.Diagnostics = []StageDiagnostic{{Code: GapValueBindingBudget}, {Code: GapValueDefinitionMissing}, {Code: GapValueBindingBudget}, {Code: DiagnosticParseError}}
	result.Nodes = append(result.Nodes, nil, &Node{Meta: map[string]any{"existing": true}})
	PersistValueFlowCompleteness(result)
	want := []string{GapValueBindingBudget, GapValueDefinitionMissing}
	require.Equal(t, want, ValueFlowGapCodes(result.Nodes[0]))
	encoded, err := json.Marshal(result.Nodes[0])
	require.NoError(t, err)
	var restored Node
	require.NoError(t, json.Unmarshal(encoded, &restored))
	require.Equal(t, want, ValueFlowGapCodes(&restored))
	restored.Meta[MetaValueFlowGaps] = []any{nil, 1, "", GapValueBindingBudget}
	require.Equal(t, []string{GapValueBindingBudget}, ValueFlowGapCodes(&restored))
}

// TestValueFlowDiagnosticOwnership preserves original losses while isolating provably distinct callable spans.
func TestValueFlowDiagnosticOwnership(t *testing.T) {
	for _, unscoped := range []bool{false, true} {
		t.Run(map[bool]string{false: "owned", true: "unknown owner"}[unscoped], func(t *testing.T) {
			owner := &Node{ID: "owner", Kind: KindFunction, FilePath: "unit.go", StartLine: 2, StartCol: 1, EndLine: 2, EndCol: 30}
			inside := &Node{ID: "inside", FilePath: "unit.go", StartLine: 2, StartCol: 14}
			outside := &Node{ID: "outside", FilePath: "unit.go", StartLine: 2, StartCol: 40}
			result := &ExtractionResult{}
			for _, node := range []*Node{owner, inside, outside} {
				result.AddNode(node)
			}
			diagnostic := StageDiagnostic{Code: GapValueDefinitionMissing, Symbol: owner.ID, NodeID: inside.ID, FilePath: "unit.go", Line: 2, Column: 14, Count: 1}
			if unscoped {
				diagnostic.Symbol = "unknown"
			}
			result.Quality.Diagnostics = []StageDiagnostic{diagnostic, diagnostic}
			PersistValueFlowCompleteness(result)
			for _, node := range []*Node{owner, inside, outside} {
				got, err := ValueFlowDiagnostics(node)
				require.NoError(t, err)
				if node == outside && !unscoped {
					require.Empty(t, got)
					continue
				}
				require.Equal(t, []StageDiagnostic{diagnostic}, got)
				data, err := json.Marshal(node)
				require.NoError(t, err)
				var restored Node
				require.NoError(t, json.Unmarshal(data, &restored))
				got, err = ValueFlowDiagnostics(&restored)
				require.NoError(t, err)
				require.Equal(t, []StageDiagnostic{diagnostic}, got)
			}
			before := ValueFlowDiagnosticIdentity(&diagnostic)
			RewriteValueBindingReferences(inside.Meta, func(id string) string { return "scoped:" + id })
			got, err := ValueFlowDiagnostics(inside)
			require.NoError(t, err)
			require.Equal(t, "scoped:"+diagnostic.Symbol, got[0].Symbol)
			require.Equal(t, "scoped:"+diagnostic.NodeID, got[0].NodeID)
			require.NotEqual(t, before, ValueFlowDiagnosticIdentity(&got[0]))
		})
	}
	require.Empty(t, ValueFlowDiagnosticIdentity(nil))
	_, err := ValueFlowDiagnostics(&Node{Meta: map[string]any{MetaValueFlowDiagnostics: "invalid"}})
	require.Error(t, err)
}
