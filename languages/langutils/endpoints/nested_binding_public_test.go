package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestRewriteNestedCallableEdgesPreservesOwnershipAndReachingLocal checks the public nested boundary.
func TestRewriteNestedCallableEdgesPreservesOwnershipAndReachingLocal(t *testing.T) {
	owner := &basetypes.Node{Kind: basetypes.KindFunction, Name: "outer", FilePath: "nested.js", StartLine: 1, StartCol: 1, Language: basetypes.LanguageJavaScript}
	owner.InitNodeID()
	closure := &basetypes.Node{Kind: basetypes.KindClosure, Name: "callback", FilePath: "nested.js", StartLine: 3, StartCol: 1, EndLine: 7, Language: basetypes.LanguageJavaScript}
	closure.InitNodeID()
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "callee", Language: basetypes.LanguageJavaScript}.InitToNodeID()
	local := &basetypes.Node{Kind: basetypes.KindLocal, Name: "value", FilePath: "nested.js", StartLine: 4, StartCol: 2, Language: basetypes.LanguageJavaScript}
	local.InitNodeID()
	unknown := basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", Language: basetypes.LanguageJavaScript}.InitToNodeID()
	read := &basetypes.Edge{Kind: basetypes.EdgeReads, From: owner.ID, To: unknown, Line: 5, SourceCol: 3}
	call := &basetypes.Edge{Kind: basetypes.EdgeCalls, From: owner.ID, To: callee, Line: 5, SourceCol: 4}
	outside := &basetypes.Edge{Kind: basetypes.EdgeReads, From: owner.ID, To: unknown, Line: 2}
	unrelated := &basetypes.Edge{Kind: basetypes.EdgeValueFlow, From: owner.ID, To: unknown, Line: 5}
	missing := &basetypes.Edge{Kind: basetypes.EdgeReads, From: owner.ID, To: (basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "missing"}).InitToNodeID(), Line: 5}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{nil, read, call, outside, unrelated, missing}}
	earlier, future := *local, *local
	earlier.StartLine, earlier.StartCol, earlier.ID = 3, 1, ""
	future.StartLine, future.StartCol, future.ID = 6, 1, ""
	earlier.InitNodeID()
	future.InitNodeID()
	request := NestedCallableRewrite{OwnerID: owner.ID, Callable: closure, Locals: map[string][]NestedLocalBinding{
		"value": {{ID: earlier.ID, Line: 3, Col: 1}, {ID: local.ID, Line: 4, Col: 2}, {ID: future.ID, Line: 6, Col: 1}},
	}}
	RewriteNestedCallableEdges(request, result)
	require.Equal(t, closure.ID, read.From)
	require.Equal(t, local.ID, read.To)
	require.Equal(t, basetypes.OriginASTResolved, read.Origin)
	require.Equal(t, basetypes.ResolutionResolved, read.ResolutionState)
	require.NotZero(t, read.ResolutionEvidence&basetypes.EvidenceLexicalScope)
	require.Equal(t, closure.ID, call.From)
	require.Equal(t, callee, call.To)
	require.Equal(t, owner.ID, outside.From)
	require.Equal(t, unknown, outside.To)
	require.Equal(t, owner.ID, unrelated.From)
	require.Equal(t, closure.ID, missing.From)
	require.True(t, basetypes.IsUnresolvedTarget(missing.To))
	RewriteNestedCallableEdges(NestedCallableRewrite{}, result)
	RewriteNestedCallableEdges(request, nil)
}

// TestResolverBoundaryReasonPreservation keeps unresolved facts explicit without overriding producer reasons.
func TestResolverBoundaryReasonPreservation(t *testing.T) {
	owner := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "owner", FilePath: "source.py", StartLine: 1, StartCol: 1, Language: basetypes.LanguagePython, IsResolved: true}.InitToNodeID()
	unknown := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", Language: basetypes.LanguagePython}.InitToNodeID()
	first := &basetypes.Edge{From: owner, To: unknown, Kind: basetypes.EdgeCalls}
	second := &basetypes.Edge{From: owner, To: unknown, Kind: basetypes.EdgeCalls, Meta: map[string]any{basetypes.MetaResolverReason: "producer reason"}}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{nil, first, second, {From: owner, To: owner, Kind: basetypes.EdgeCalls}}}
	MarkResolverOwnedUnresolvedEdges(result)
	require.Equal(t, basetypes.ResolverReasonCrossFileOrDynamic, first.Meta[basetypes.MetaResolverReason])
	require.Equal(t, "producer reason", second.Meta[basetypes.MetaResolverReason])
	MarkResolverOwnedUnresolvedEdges(nil)
}
