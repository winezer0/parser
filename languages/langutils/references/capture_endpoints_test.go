package references

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileCaptureEndpointsUsesNearestPreviousBinding(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	oldID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "count", FilePath: "closure.go",
		StartLine: 10, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	wantID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "count", FilePath: "closure.go",
		StartLine: 20, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	captureID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "count", IsResolved: false,
	}.ToNodeID()
	closureID := basetypes.ToNode{
		NodeKind: basetypes.KindClosure, Name: "closure@21", FilePath: "closure.go",
		StartLine: 21, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()

	result.AddNode(&basetypes.Node{
		ID: oldID, Kind: basetypes.KindLocal, Name: "count",
		FilePath: "closure.go", StartLine: 10, Language: basetypes.LanguageGo,
	})
	result.AddNode(&basetypes.Node{
		ID: wantID, Kind: basetypes.KindLocal, Name: "count",
		FilePath: "closure.go", StartLine: 20, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: closureID, To: captureID, Kind: basetypes.EdgeCaptures,
		SourceFile: "closure.go", Line: 22,
		Meta: map[string]any{
			basetypes.MetaName: "count",
		},
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "closure.go", FileID: "closure.go", Language: basetypes.LanguageGo, Result: result})
	ResolveFileCaptureEndpoints(em)

	if result.Edges[0].To != wantID {
		t.Fatalf("capture endpoint mismatch: want %s, got %s", wantID, result.Edges[0].To)
	}
}
