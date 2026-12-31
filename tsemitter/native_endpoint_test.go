package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestEdgePreservesResolvedNativeTarget(t *testing.T) {
	emitter := NewNodeEmitter(NodeEmitterConfig{
		FilePath: "fixture.go", Language: basetypes.LanguageGo,
		Context: &basetypes.ParserContext{Workspace: &basetypes.WorkspaceContext{ScopeID: "scope"}},
	})
	node := &basetypes.Node{Kind: basetypes.KindFunction, Name: "callee", FilePath: "fixture.go",
		StartLine: 3, Language: basetypes.LanguageGo, ScopeID: "scope"}
	node.ID = node.IdentityTarget().NativeNodeID()
	target := node.IdentityTarget()
	if got := emitter.ToNodeID(target); got != node.ID {
		t.Fatalf("target identity = %q, want %q", got, node.ID)
	}
	edge := emitter.Edge(EdgeSpec{From: "caller", To: target, Kind: basetypes.EdgeCalls, Line: 7})
	if edge.To != node.ID || edge.UnresolvedTarget != nil || edge.Origin != basetypes.OriginASTResolved {
		t.Fatalf("emitted edge changed the materialized endpoint: %#v", edge)
	}
}
