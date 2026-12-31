package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRebindCallableParameters preserves parameter identity and unrelated edges.
func TestRebindCallableParameters(t *testing.T) {
	var absent *NodeEmitter
	absent.RebindCallableParameters(nil)
	(&NodeEmitter{}).RebindCallableParameters(nil)
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "arrow.js", Language: basetypes.LanguageJavaScript, Result: &basetypes.ExtractionResult{}})
	parameter := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: "value", FilePath: "arrow.js", IsResolved: true}.InitToNodeID()
	local := basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "local", FilePath: "arrow.js", IsResolved: true}.InitToNodeID()
	owner := basetypes.ToNode{NodeKind: basetypes.KindClosure, Name: "literal", FilePath: "arrow.js", IsResolved: true}.InitToNodeID()
	for _, test := range []struct {
		name            string
		kind            basetypes.EdgeKind
		from, old, want string
	}{
		{"parameter", basetypes.EdgeParamOf, parameter, "named", owner},
		{"membership", basetypes.EdgeMemberOf, parameter, "named", owner},
		{"local", basetypes.EdgeMemberOf, local, "named", "named"},
		{"unrelated kind", basetypes.EdgeArgOf, parameter, "named", "named"},
		{"unknown owner", basetypes.EdgeParamOf, parameter, "other", "other"},
	} {
		t.Run(test.name, func(t *testing.T) {
			edge := &basetypes.Edge{Kind: test.kind, From: test.from, To: test.old}
			emitter.Result.Edges = []*basetypes.Edge{nil, edge}
			emitter.RebindCallableParameters(map[string]string{"named": owner})
			if edge.To != test.want || edge.From != test.from {
				t.Fatalf("identity = %q -> %q, want %q -> %q", edge.From, edge.To, test.from, test.want)
			}
		})
	}
}

// TestRebindNativeCallableParameters uses local node facts to retain compact endpoint IDs.
func TestRebindNativeCallableParameters(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "arrow.js", Language: basetypes.LanguageJavaScript, Result: result})
	parameter := &basetypes.Node{Kind: basetypes.KindParam, Name: "value", FilePath: "arrow.js", Language: basetypes.LanguageJavaScript}
	owner := &basetypes.Node{Kind: basetypes.KindClosure, Name: "literal", FilePath: "arrow.js", Language: basetypes.LanguageJavaScript}
	parameter.ID = parameter.IdentityTarget().NativeNodeID()
	owner.ID = owner.IdentityTarget().NativeNodeID()
	result.AddNode(parameter)
	result.AddNode(owner)
	virtual := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "named"}
	virtual.ID = virtual.NativeNodeID()
	edge := &basetypes.Edge{Kind: basetypes.EdgeParamOf, From: parameter.ID}
	edge.SetTarget(virtual)
	result.AddEdge(edge)
	emitter.RebindCallableParameters(map[string]string{virtual.ID: owner.ID})
	if edge.To != owner.ID || edge.From != parameter.ID || edge.HasUnresolvedTarget() {
		t.Fatalf("wrong native parameter identity or unresolved facts: %+v", edge)
	}
}
