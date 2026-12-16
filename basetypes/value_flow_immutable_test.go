package basetypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFrozenDiagnosticsPreserveOwnership verifies sharing never exposes mutable storage.
func TestFrozenDiagnosticsPreserveOwnership(t *testing.T) {
	diagnostic := StageDiagnostic{Code: GapValueDefinitionMissing, FilePath: "flow.go", Line: 3, Count: 1}
	original := []StageDiagnostic{diagnostic}
	nodes := []*Node{{Meta: map[string]any{MetaValueFlowDiagnostics: original}}, {Meta: map[string]any{MetaValueFlowDiagnostics: []StageDiagnostic{diagnostic}}}}
	require.NoError(t, FreezeValueFlowDiagnostics(nodes))
	require.True(t, IsFrozenValueFlowDiagnostics(nodes[0].Meta[MetaValueFlowDiagnostics]))
	require.False(t, IsFrozenValueFlowDiagnostics(original))
	require.Same(t, nodes[0].Meta[MetaValueFlowDiagnostics], nodes[1].Meta[MetaValueFlowDiagnostics])
	original[0].Message = "changed"
	got, err := ValueFlowDiagnostics(nodes[0])
	require.NoError(t, err)
	require.Equal(t, []StageDiagnostic{diagnostic}, got)
	got[0].Message = "changed again"
	encoded, err := json.Marshal(nodes[0].Meta[MetaValueFlowDiagnostics])
	require.NoError(t, err)
	expected, err := json.Marshal([]StageDiagnostic{diagnostic})
	require.NoError(t, err)
	require.Equal(t, string(expected), string(encoded))
	require.NoError(t, AddValueFlowDiagnostic(nodes[0], StageDiagnostic{Code: GapValueBindingBudget, Count: 1}))
	got, err = ValueFlowDiagnostics(nodes[1])
	require.NoError(t, err)
	require.Equal(t, []StageDiagnostic{diagnostic}, got)
}

// TestFrozenDiagnosticsBoundaries preserves sequence identity and corruption errors.
func TestFrozenDiagnosticsBoundaries(t *testing.T) {
	first := StageDiagnostic{Code: GapValueDefinitionMissing, Count: 1}
	second := StageDiagnostic{Code: GapValueBindingBudget, Count: 1}
	nodes := []*Node{nil, {}, {Meta: map[string]any{MetaValueFlowDiagnostics: []StageDiagnostic{first, second}}}, {Meta: map[string]any{MetaValueFlowDiagnostics: []StageDiagnostic{second, first}}}}
	require.NoError(t, FreezeValueFlowDiagnostics(nodes))
	require.NotSame(t, nodes[2].Meta[MetaValueFlowDiagnostics], nodes[3].Meta[MetaValueFlowDiagnostics])
	changed, err := RemoveValueFlowDiagnostic(nodes[2], first)
	require.NoError(t, err)
	require.True(t, changed)
	got, err := ValueFlowDiagnostics(nodes[3])
	require.NoError(t, err)
	require.Equal(t, []StageDiagnostic{second, first}, got)
	require.Error(t, FreezeValueFlowDiagnostics([]*Node{{Meta: map[string]any{MetaValueFlowDiagnostics: "corrupt"}}}))
	var empty *valueFlowDiagnosticSet
	encoded, err := empty.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, "null", string(encoded))
}

// TestFrozenDiagnosticsRewriteAndPersistence preserve sibling identity across mutation paths.
func TestFrozenDiagnosticsRewriteAndPersistence(t *testing.T) {
	diagnostic := StageDiagnostic{Code: GapValueDefinitionMissing, NodeID: "node", Symbol: "owner", Count: 1}
	nodes := []*Node{{Meta: map[string]any{MetaValueFlowDiagnostics: []StageDiagnostic{diagnostic}}}, {Meta: map[string]any{MetaValueFlowDiagnostics: []StageDiagnostic{diagnostic}}}}
	require.NoError(t, FreezeValueFlowDiagnostics(nodes))
	rewriteValueFlowDiagnostics(nodes[0].Meta, func(value string) string { return "scoped/" + value })
	got, err := ValueFlowDiagnostics(nodes[0])
	require.NoError(t, err)
	expected := diagnostic
	expected.NodeID, expected.Symbol = "scoped/node", "scoped/owner"
	require.Equal(t, []StageDiagnostic{expected}, got)
	additional := StageDiagnostic{Code: GapValueBindingBudget, Count: 1}
	persistValueDiagnostics(nodes[1], []StageDiagnostic{additional})
	got, err = ValueFlowDiagnostics(nodes[1])
	require.NoError(t, err)
	require.Equal(t, []StageDiagnostic{diagnostic, additional}, got)
	encoded, err := json.Marshal(nodes[0])
	require.NoError(t, err)
	var reopened Node
	require.NoError(t, json.Unmarshal(encoded, &reopened))
	got, err = ValueFlowDiagnostics(&reopened)
	require.NoError(t, err)
	require.Equal(t, []StageDiagnostic{expected}, got)
}
