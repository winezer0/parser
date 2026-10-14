package endpoints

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

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "func_call.c", FileID: "func_call.c", Language: basetypes.LanguageC, Result: result})
	ResolveFileSymbolEndpoints(em)

	if result.Edges[0].From != fnID {
		t.Fatalf("expected language fallback resolution, got %s", result.Edges[0].From)
	}
}

// TestResolveFileSymbolEndpointsKeepsUnknownReceiverFieldUnresolved checks type evidence.
func TestResolveFileSymbolEndpointsKeepsUnknownReceiverFieldUnresolved(t *testing.T) {
	const filePath = "shadow.cpp"
	fieldID := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "value", TypeName: "Box", FilePath: filePath, StartLine: 2, IsResolved: true}.ToNodeID()
	unresolvedID := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "value", TypeName: "Box", IsResolved: false}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddNode(&basetypes.Node{ID: fieldID, Kind: basetypes.KindField, Name: "value", TypeName: "Box", FilePath: filePath, StartLine: 2})
	result.AddEdge(&basetypes.Edge{
		From: fieldID, To: unresolvedID, Kind: basetypes.EdgeReads, SourceFile: filePath, Line: 4,
		Meta: map[string]any{basetypes.MetaReceiverType: "Box", basetypes.MetaReceiverEvidence: basetypes.ReceiverEvidenceNone},
	})
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageCpp, Result: result}
	ResolveFileSymbolEndpoints(em)
	if result.Edges[0].To != unresolvedID {
		t.Fatalf("unknown receiver field resolved to %s", result.Edges[0].To)
	}
}
