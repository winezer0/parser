package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReturnBindingOrigin grades assignment evidence without upgrading opaque propagation.
func TestReturnBindingOrigin(t *testing.T) {
	callee := ToNode{NodeKind: KindFunction, Name: "read", IsResolved: true}.ToNodeID()
	value := ToNode{NodeKind: KindLocal, Name: "value", IsResolved: true}.ToNodeID()
	tests := []struct {
		name   string
		change func(*Edge)
		want   string
	}{
		{"exact binding", func(*Edge) {}, OriginASTResolved},
		{"second slot", func(e *Edge) { e.Meta[MetaReturnPosition] = 1 }, OriginASTResolved},
		{"missing caller", func(e *Edge) { delete(e.Meta, MetaCallerCallable) }, OriginASTInferred},
		{"missing slot", func(e *Edge) { delete(e.Meta, MetaReturnPosition) }, OriginASTInferred},
		{"unmarked result", func(e *Edge) { delete(e.Meta, MetaReturnsToCall) }, OriginASTInferred},
		{"other relation", func(e *Edge) { e.Kind = EdgeArgOf }, OriginASTInferred},
		{"negative slot", func(e *Edge) { e.Meta[MetaReturnPosition] = -1 }, OriginASTInferred},
		{"missing location", func(e *Edge) { e.SourceCol = 0 }, OriginASTInferred},
		{"explicit site", func(e *Edge) { e.SourceCol = 0; e.Meta[MetaCallSiteID] = "site" }, OriginASTResolved},
		{"unknown callee", func(e *Edge) { e.From = ToNode{NodeKind: KindFunction, Name: "read"}.ToNodeID() }, OriginASTInferred},
		{"unknown receiver", func(e *Edge) { e.To = ToNode{NodeKind: KindLocal, Name: "value"}.ToNodeID() }, OriginASTInferred},
		{"caller placeholder", func(e *Edge) { e.From = "owner" }, OriginASTInferred},
		{"candidate", func(e *Edge) { e.Meta[MetaCandidate] = true }, OriginASTInferred},
		{"candidate proof", func(e *Edge) { e.Meta[MetaValueProof] = ValueProofCandidate }, OriginASTInferred},
		{"opaque assumption", func(e *Edge) { e.Meta[MetaValueAssumption] = ValueAssumptionOpaqueCall }, OriginASTInferred},
		{"conflicting callee", func(e *Edge) { e.Meta[MetaCalleeTarget] = value }, OriginASTInferred},
		{"compiler origin", func(e *Edge) { e.Origin = OriginLSPResolved }, OriginLSPResolved},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edge := &Edge{From: callee, To: value, Kind: EdgeReturnsTo, Origin: OriginASTInferred,
				SourceFile: "flow.go", Line: 4, SourceCol: 8, Meta: map[string]any{
					MetaCallerCallable: "owner", MetaReturnsToCall: true, MetaReturnPosition: 0,
				}}
			tt.change(edge)
			require.Equal(t, tt.want, ReturnBindingOrigin(edge, func(id string) bool {
				return id == callee || id == value
			}))
		})
	}
	require.Equal(t, OriginUnknown, ReturnBindingOrigin(nil, IsResolvedTarget))
}

// TestCallFactMetadata retains caller identity without sharing mutable argument metadata.
func TestCallFactMetadata(t *testing.T) {
	fact := CallFact{Caller: "owner", Callee: "callee"}
	input := map[string]any{MetaCandidate: true}
	argument := fact.ArgumentMetadata(CallArgumentFact{Position: 2, Meta: input})
	require.Equal(t, map[string]any{MetaCandidate: true, MetaCallerCallable: "owner", MetaCalleeTarget: "callee", MetaArgIndex: 2}, argument)
	argument[MetaCandidate] = false
	require.Equal(t, true, input[MetaCandidate])
	require.Equal(t, map[string]any{MetaCallerCallable: "owner", MetaCalleeTarget: "callee", MetaReturnsToCall: true, MetaReturnPosition: 0}, fact.ResultMetadata(CallResultFact{}))
	require.Equal(t, 3, fact.ResultMetadata(CallResultFact{Position: 3, Meta: map[string]any{MetaReturnPosition: 1}})[MetaReturnPosition])
	require.Empty(t, (CallFact{}).ResultMetadata(CallResultFact{}))
}
