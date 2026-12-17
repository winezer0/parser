package basetypes

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestBatchedValueDiagnostics preserves ordering, evidence, duplicates and independent slice ownership.
func TestBatchedValueDiagnostics(t *testing.T) {
	first := StageDiagnostic{Code: GapValueDefinitionMissing, FilePath: "batch.go", Line: 2, Column: 3, Count: 1}
	second := first
	second.Column = 9
	budget := StageDiagnostic{Code: GapValueBindingBudget, FilePath: "batch.go", Line: 4, Count: 2}
	backing := make([]StageDiagnostic, 1, 16)
	backing[0] = first
	nodes := []*Node{{ID: "left", Meta: map[string]any{MetaValueFlowDiagnostics: backing}}, {ID: "right"}}
	result := &ExtractionResult{Nodes: nodes}
	result.Quality.Diagnostics = []StageDiagnostic{first, second, first, budget, second}
	PersistValueFlowCompleteness(result)
	// Repeated persistence takes the merge path after initializing a fresh node.
	PersistValueFlowCompleteness(result)
	for _, node := range nodes {
		got, err := ValueFlowDiagnostics(node)
		require.NoError(t, err)
		require.Equal(t, []StageDiagnostic{first, second, budget}, got)
		require.Equal(t, []string{GapValueBindingBudget, GapValueDefinitionMissing}, ValueFlowGapCodes(node))
	}
	nodes[0].Meta[MetaValueFlowDiagnostics].([]StageDiagnostic)[1].Column = 100
	require.Equal(t, 9, nodes[1].Meta[MetaValueFlowDiagnostics].([]StageDiagnostic)[1].Column)
	require.Equal(t, 9, result.Quality.Diagnostics[1].Column)
	require.Equal(t, first, backing[0])
	PersistValueFlowCompleteness(&ExtractionResult{Nodes: []*Node{{ID: "clean"}}})
}

// BenchmarkPersistValueFlowCompleteness measures repeated evidence without reducing its coverage.
func BenchmarkPersistValueFlowCompleteness(b *testing.B) {
	for b.Loop() {
		result := &ExtractionResult{}
		for i := range 100 {
			result.Nodes = append(result.Nodes, &Node{ID: fmt.Sprint(i)})
			result.Quality.Diagnostics = append(result.Quality.Diagnostics, StageDiagnostic{Code: GapValueDefinitionMissing, FilePath: "batch.go", Line: i + 1, Column: 1, Count: 1})
		}
		PersistValueFlowCompleteness(result)
	}
}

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

// TestSharedCatalogValueFlowOwnership distinguishes explicit declaration evidence
// from fallback evidence belonging to another source node.
func TestSharedCatalogValueFlowOwnership(t *testing.T) {
	for _, layer := range []SystemLayer{SystemLayerBuiltin, SystemLayerStdlib} {
		t.Run(string(layer), func(t *testing.T) {
			shared := &Node{ID: "catalog", Kind: KindType, SystemLayer: layer, DeclarationOrigin: DeclarationSynthetic}
			source := &Node{ID: "source", Kind: KindLocal, FilePath: "gap.go"}
			result := &ExtractionResult{}
			result.AddNode(shared)
			result.AddNode(source)
			fallback := StageDiagnostic{Code: GapValueDefinitionMissing, Symbol: "missing-owner", NodeID: source.ID, FilePath: source.FilePath, Line: 3, Column: 5, Count: 1}
			explicit := StageDiagnostic{Code: GapOpaqueValueFlow, NodeID: shared.ID, Count: 1}
			result.Quality.Diagnostics = []StageDiagnostic{fallback, explicit}
			PersistValueFlowCompleteness(result)
			got, err := ValueFlowDiagnostics(shared)
			require.NoError(t, err)
			require.Equal(t, []StageDiagnostic{explicit}, got)
			require.Equal(t, []string{GapOpaqueValueFlow}, ValueFlowGapCodes(shared))
			got, err = ValueFlowDiagnostics(source)
			require.NoError(t, err)
			require.Contains(t, got, fallback)
			require.Contains(t, ValueFlowGapCodes(source), GapValueDefinitionMissing)
		})
	}
}
