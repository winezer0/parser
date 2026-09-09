package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestMaterializeParserOwnedEndpointsCreatesConstantNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "cmd", FilePath: "main.go",
		StartLine: 6, StartCol: 2, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	literalID := basetypes.ToNode{
		NodeKind: basetypes.KindConstant, Name: "\"whoami\"",
		Language: basetypes.LanguageGo, IsResolved: false,
	}.ToNodeID()

	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "cmd",
		FilePath: "main.go", StartLine: 6, StartCol: 2, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: literalID, To: localID, Kind: basetypes.EdgeValueFlow,
		SourceFile: "main.go", Line: 6,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	wantID := basetypes.ToNode{
		NodeKind: basetypes.KindConstant, Name: "\"whoami\"", FilePath: "main.go",
		StartLine: 6, StartCol: 0, PkgName: "inline",
		Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	if result.Edges[0].From != wantID {
		t.Fatalf("constant endpoint mismatch: want %s, got %s", wantID, result.Edges[0].From)
	}
	if len(result.ConstValues) != 1 || result.ConstValues[0].NodeID != wantID {
		t.Fatalf("constant value record mismatch: %#v", result.ConstValues)
	}
}
