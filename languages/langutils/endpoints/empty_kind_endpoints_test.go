package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestNormalizeNativeCallableFacts retains scope and invocation identity for both endpoint roles.
func TestNormalizeNativeCallableFacts(t *testing.T) {
	bare := basetypes.ToNode{Name: "Reader.open", Language: basetypes.LanguageGo, ScopeID: "project"}
	bare.ID = bare.NativeNodeID()
	call := &basetypes.Edge{From: "owner", To: bare.ID, UnresolvedTarget: bare.Clone(), Kind: basetypes.EdgeCalls}
	binding := &basetypes.Edge{From: bare.ID, UnresolvedSource: bare.Clone(), To: "result", Kind: basetypes.EdgeReturnsTo,
		Meta: map[string]any{basetypes.MetaCalleeTarget: bare.ID}}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{call, binding}}
	NormalizeEmptyKindEndpoints(&tsemitter.NodeEmitter{Language: bare.Language, Result: result})
	target, unresolved := call.UnresolvedTargetInfo()
	source, unresolvedSource := binding.UnresolvedSourceInfo()
	if !unresolved || !unresolvedSource || target.NodeKind != basetypes.KindMethod || target.Method != "open" ||
		target.ScopeID != bare.ScopeID || target.ID != target.NativeNodeID() || binding.From != call.To ||
		source.ID != target.ID || binding.Meta[basetypes.MetaCalleeTarget] != target.ID {
		t.Fatalf("normalized compact call or source differs: target=%+v source=%+v", target, source)
	}
}

func TestNormalizeEmptyKindEndpointsRewritesBareArgTarget(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	edge := &basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", IsResolved: true}.InitToNodeID(),
		To:   basetypes.ToNode{Name: "println", IsResolved: true}.InitToNodeID(),
		Kind: basetypes.EdgeArgOf,
		Line: 3,
	}
	result.AddEdge(edge)
	em := &tsemitter.NodeEmitter{Language: basetypes.LanguageKotlin, Result: result}

	NormalizeEmptyKindEndpoints(em)

	target := result.EdgeTargetIdentity(edge)
	if target.IsResolved || target.NodeKind != basetypes.KindFunction || target.Name != "println" {
		t.Fatalf("expected unresolved function target, got %s", edge.To)
	}
}

func TestNormalizeEmptyKindEndpointsRewritesMethodName(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	edge := &basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", IsResolved: true}.InitToNodeID(),
		To:   basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "trim", Language: basetypes.LanguageTypeScript}.InitToNodeID(),
		Kind: basetypes.EdgeCalls,
		Line: 5,
	}
	result.AddEdge(edge)
	em := &tsemitter.NodeEmitter{Language: basetypes.LanguageTypeScript, Result: result}

	NormalizeEmptyKindEndpoints(em)

	target := result.EdgeTargetIdentity(edge)
	if target.NodeKind != basetypes.KindMethod || target.Name != "trim" || target.Method != "trim" {
		t.Fatalf("expected method name normalization, got %s", edge.To)
	}
}
