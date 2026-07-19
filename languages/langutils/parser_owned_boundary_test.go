package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestMaterializeParserOwnedEndpointsKeepsCrossFileDynamicTargetUnresolved(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "handler", FilePath: "app.ts",
		StartLine: 1, Language: basetypes.LanguageTypeScript, IsResolved: true,
	}.ToNodeID()
	targetID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "findUser", PkgName: "services/user",
		Language: basetypes.LanguageTypeScript, IsResolved: false,
	}.ToNodeID()
	result.AddEdge(&basetypes.Edge{
		From: callerID, To: targetID, Kind: basetypes.EdgeCalls,
		SourceFile: "app.ts", Line: 2,
	})

	em := basetypes.NewNodeEmitter(nil, "app.ts", "app.ts", basetypes.LanguageTypeScript, result)
	MaterializeParserOwnedEndpoints(&em)

	if result.Edges[0].To != targetID {
		t.Fatalf("cross-file dynamic endpoint should remain unresolved: want %s, got %s", targetID, result.Edges[0].To)
	}
	if len(result.Nodes) != 0 {
		t.Fatalf("cross-file dynamic endpoint should not create parser-owned nodes: %#v", result.Nodes)
	}
}
