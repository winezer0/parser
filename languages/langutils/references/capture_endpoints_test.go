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

// TestCaptureLexicalAuthorityRejectsNameFallback preserves missing or absent declarations without guessing another scope.
func TestCaptureLexicalAuthorityRejectsNameFallback(t *testing.T) {
	for _, hasGlobal := range []bool{false, true} {
		result := &basetypes.ExtractionResult{LexicalSnapshot: &basetypes.LexicalSnapshot{
			Version: basetypes.LexicalVersion, Complete: true,
			Scopes: []basetypes.LexicalScopeFact{
				{ID: 1, Kind: basetypes.LexicalFile, Start: basetypes.LexicalPosition{Line: 1, Column: 1}, End: basetypes.LexicalPosition{Line: 10, Column: 1}},
				{ID: 2, ParentID: 1, Kind: basetypes.LexicalFunction, Start: basetypes.LexicalPosition{Line: 3, Column: 1}, End: basetypes.LexicalPosition{Line: 4, Column: 1}},
				{ID: 3, ParentID: 1, Kind: basetypes.LexicalFunction, Start: basetypes.LexicalPosition{Line: 5, Column: 8}, End: basetypes.LexicalPosition{Line: 6, Column: 2}},
			},
			Bindings: []basetypes.LexicalBindingFact{{Name: "value", ScopeID: 2, Kind: basetypes.LexicalVariable,
				Declaration: basetypes.LexicalPosition{Line: 3, Column: 10}, VisibleFrom: basetypes.LexicalPosition{Line: 3, Column: 20}}},
		}}
		if hasGlobal {
			result.LexicalSnapshot.Bindings = append(result.LexicalSnapshot.Bindings, basetypes.LexicalBindingFact{Name: "value", ScopeID: 1, Kind: basetypes.LexicalVariable,
				Declaration: basetypes.LexicalPosition{Line: 2, Column: 5}, VisibleFrom: basetypes.LexicalPosition{Line: 1, Column: 1}})
		}
		em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "capture.go", Language: basetypes.LanguageGo, Result: result})
		owner := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindClosure, Name: "closure", StartLine: 5, StartCol: 8, OwnedByCurrentModule: true})
		unrelated := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: "value", StartLine: 3, StartCol: 10, OwnedByCurrentModule: true})
		result.AddNode(owner)
		result.AddNode(unrelated)
		target := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: "value", Language: basetypes.LanguageGo})
		edge := em.Edge(tsemitter.EdgeSpec{From: owner.ID, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeCaptures, Line: 5, SourceCol: 20,
			Meta: map[string]any{basetypes.MetaName: "value"}, Origin: basetypes.OriginASTInferred})
		result.AddEdge(edge)
		ResolveFileCaptureEndpoints(em)
		if edge.To != target {
			t.Fatalf("global=%t capture guessed unrelated storage: %s", hasGlobal, edge.To)
		}
	}
}
