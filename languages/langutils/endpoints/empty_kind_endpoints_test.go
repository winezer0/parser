package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestNormalizeEmptyKindEndpointsRewritesBareArgTarget(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	edge := &basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", IsResolved: true}.ToNodeID(),
		To:   basetypes.ToNode{Name: "println", IsResolved: true}.ToNodeID(),
		Kind: basetypes.EdgeArgOf,
		Line: 3,
	}
	result.AddEdge(edge)
	em := &tsemitter.NodeEmitter{Language: basetypes.LanguageKotlin, Result: result}

	NormalizeEmptyKindEndpoints(em)

	target := basetypes.ToNodeFromID(edge.To)
	if target.IsResolved || target.NodeKind != basetypes.KindFunction || target.Name != "println" {
		t.Fatalf("expected unresolved function target, got %s", edge.To)
	}
}

func TestNormalizeEmptyKindEndpointsRewritesMethodName(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	edge := &basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", IsResolved: true}.ToNodeID(),
		To:   basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "trim", Language: basetypes.LanguageTypeScript}.ToNodeID(),
		Kind: basetypes.EdgeCalls,
		Line: 5,
	}
	result.AddEdge(edge)
	em := &tsemitter.NodeEmitter{Language: basetypes.LanguageTypeScript, Result: result}

	NormalizeEmptyKindEndpoints(em)

	target := basetypes.ToNodeFromID(edge.To)
	if target.NodeKind != basetypes.KindMethod || target.Name != "trim" || target.Method != "trim" {
		t.Fatalf("expected method name normalization, got %s", edge.To)
	}
}
