package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileSymbolEndpointsUsesEmitterLanguageFallback(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fnID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "run_child", FilePath: "func_call.c",
		StartLine: 4, Language: basetypes.LanguageC, IsResolved: true,
	}.ToNodeID()
	unresolvedID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "run_child", IsResolved: false,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: fnID, Kind: basetypes.KindFunction, Name: "run_child",
		FilePath: "func_call.c", StartLine: 4,
	})
	result.AddEdge(&basetypes.Edge{
		From: unresolvedID, To: fnID, Kind: basetypes.EdgeReturnsTo,
		SourceFile: "func_call.c", Line: 5,
	})

	em := tsemitter.NewNodeEmitter(nil, "func_call.c", "func_call.c", basetypes.LanguageC, result)
	ResolveFileSymbolEndpoints(&em)

	if result.Edges[0].From != fnID {
		t.Fatalf("expected language fallback resolution, got %s", result.Edges[0].From)
	}
}
