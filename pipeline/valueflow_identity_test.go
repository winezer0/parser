package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callable"
)

// TestFullValueFlowIdentitySelection preserves native IDs without selecting foreign scopes.
func TestFullValueFlowIdentitySelection(t *testing.T) {
	native := &basetypes.Node{ID: "native", Kind: basetypes.KindFunction, Name: "run", FilePath: "flow.py", StartLine: 3, StartCol: 1, ScopeID: "selected"}
	foreign := *native
	foreign.ID, foreign.ScopeID = "foreign", "other"
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{native, &foreign}}
	ctx := &basetypes.HandlerCtx{FullValueFlowCandidates: map[string]bool{callable.CallableIdentity(native): true}}
	applyFullValueFlowComplexityBudget(result, ctx)
	if !ctx.FullValueFlowCandidates[native.ID] || ctx.FullValueFlowCandidates[foreign.ID] || result.FullValueFlow.CandidateCount != 1 {
		t.Fatalf("native selection or scope isolation lost: %+v counts=%+v", ctx.FullValueFlowCandidates, result.FullValueFlow)
	}
}

// TestFullValueFlowIdentityComplexityRejection removes every accepted lookup alias.
func TestFullValueFlowIdentityComplexityRejection(t *testing.T) {
	native := &basetypes.Node{ID: "native", Kind: basetypes.KindFunction, Name: "run", FilePath: "flow.py", StartLine: 3, StartCol: 1,
		Meta: map[string]any{basetypes.MetaCanonicalCallableID: "canonical", basetypes.MetaComplexity: 9}}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{native}}
	serialized := (basetypes.ToNode{Name: native.Name, NodeKind: native.Kind, FilePath: native.FilePath, StartLine: native.StartLine, StartCol: native.StartCol, Language: basetypes.LanguagePython, IsResolved: true}).InitToNodeID()
	ctx := &basetypes.HandlerCtx{FullValueFlowMaxComplexity: 2, FullValueFlowCandidates: map[string]bool{serialized: true, callable.CallableIdentity(native): true}}
	applyFullValueFlowComplexityBudget(result, ctx)
	if len(ctx.FullValueFlowCandidates) != 0 || result.FullValueFlow.ComplexityRejectedCount != 1 || result.FullValueFlow.CandidateCount != 1 {
		t.Fatalf("rejected callable remains selected: %+v counts=%+v", ctx.FullValueFlowCandidates, result.FullValueFlow)
	}
}
