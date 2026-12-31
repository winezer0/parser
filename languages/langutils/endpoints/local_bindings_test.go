package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestNativeLocalBindingPreservesNodeIdentity verifies that binding neither re-encodes the node nor leaves stale facts.
func TestNativeLocalBindingPreservesNodeIdentity(t *testing.T) {
	const file = "local.go"
	result := &basetypes.ExtractionResult{}
	emitter := &tsemitter.NodeEmitter{FilePath: file, Language: basetypes.LanguageGo, Result: result}
	binding := &basetypes.Node{Kind: basetypes.KindParam, Name: "input", FilePath: file, Language: emitter.Language, StartLine: 3, StartCol: 7}
	binding.ID = binding.IdentityTarget().NativeNodeID()
	target := binding.IdentityTarget()
	target.IsResolved = false
	target.ID = target.NativeNodeID()
	edge := &basetypes.Edge{From: target.ID, UnresolvedSource: target.Clone(), To: "result", Kind: basetypes.EdgeValueFlow, Line: 5}
	result.AddNode(binding)
	result.AddEdge(edge)

	ResolveFileLocalBindings(emitter)
	if !binding.HasNativeIdentity() || edge.From != binding.ID || edge.UnresolvedSource != nil {
		t.Fatalf("native local binding retained a provisional endpoint: %+v", edge)
	}
}

func TestResolveFileLocalBindingsNormalizesNodesAndEdges(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	paramID := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "cmd",
		FilePath:   "handler.go",
		StartLine:  3,
		StartCol:   10,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}.InitToNodeID()
	localID := basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       "out",
		FilePath:   "handler.go",
		StartLine:  4,
		StartCol:   2,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}.InitToNodeID()
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", IsResolved: false}

	result.AddNode(&basetypes.Node{
		ID: paramID, Kind: basetypes.KindParam, Name: "cmd",
		FilePath: "handler.go", StartLine: 3, StartCol: 10, Language: basetypes.LanguageGo,
	})
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "out",
		FilePath: "handler.go", StartLine: 4, StartCol: 2, Language: basetypes.LanguageGo,
	})
	result.AddEdge(tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "handler.go", FileID: "", Language: "", Result: nil}).Edge(tsemitter.EdgeSpec{From: paramID, To: callee, Kind: basetypes.EdgeArgOf, Line: 4}))
	result.AddEdge(&basetypes.Edge{
		From: localID, To: paramID, Kind: basetypes.EdgeValueFlow,
		SourceFile: "handler.go", Line: 5,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "handler.go", FileID: "handler.go", Language: basetypes.LanguageGo, Result: result})
	ResolveFileLocalBindings(em)

	wantParamID := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "cmd",
		FilePath:   "handler.go",
		StartLine:  3,
		StartCol:   10,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.NativeNodeID()
	wantLocalID := basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       "out",
		FilePath:   "handler.go",
		StartLine:  4,
		StartCol:   2,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.NativeNodeID()

	if result.Nodes[0].ID != wantParamID {
		t.Fatalf("param ID mismatch: want %s, got %s", wantParamID, result.Nodes[0].ID)
	}
	if result.Nodes[1].ID != wantLocalID {
		t.Fatalf("local ID mismatch: want %s, got %s", wantLocalID, result.Nodes[1].ID)
	}
	if result.Edges[0].From != wantParamID {
		t.Fatalf("arg edge From mismatch: want %s, got %s", wantParamID, result.Edges[0].From)
	}
	if result.Edges[1].From != wantLocalID || result.Edges[1].To != wantParamID {
		t.Fatalf("value_flow endpoints not rewritten: got %s -> %s", result.Edges[1].From, result.Edges[1].To)
	}
}

func TestResolveFileLocalBindingsResolvesEndpointByCurrentFileNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	resolvedID := basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       "value",
		FilePath:   "app.ts",
		StartLine:  8,
		StartCol:   4,
		Language:   basetypes.LanguageTypeScript,
		IsResolved: true,
	}.InitToNodeID()
	unresolvedEndpoint := basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       "value",
		FilePath:   "app.ts",
		StartLine:  8,
		StartCol:   4,
		Language:   basetypes.LanguageTypeScript,
		IsResolved: false,
	}.InitToNodeID()

	result.AddNode(&basetypes.Node{
		ID: resolvedID, Kind: basetypes.KindLocal, Name: "value",
		FilePath: "app.ts", StartLine: 8, StartCol: 4, Language: basetypes.LanguageTypeScript,
	})
	result.AddEdge(&basetypes.Edge{
		From: unresolvedEndpoint, To: "app.ts", Kind: basetypes.EdgeReturnsTo,
		SourceFile: "app.ts", Line: 8,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "app.ts", FileID: "app.ts", Language: basetypes.LanguageTypeScript, Result: result})
	ResolveFileLocalBindings(em)

	if result.Edges[0].From != resolvedID {
		t.Fatalf("expected endpoint resolved to current-file local node, got %s", result.Edges[0].From)
	}
}

func TestResolveFileLocalBindingsIgnoresUnknownEndpointColumn(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	resolvedID := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "cmd",
		FilePath:   "main.go",
		StartLine:  12,
		StartCol:   18,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.InitToNodeID()
	unresolvedEndpoint := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "cmd",
		FilePath:   "main.go",
		StartLine:  12,
		StartCol:   -1,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}.InitToNodeID()

	result.AddNode(&basetypes.Node{
		ID: resolvedID, Kind: basetypes.KindParam, Name: "cmd",
		FilePath: "main.go", StartLine: 12, StartCol: 18, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: unresolvedEndpoint, To: "callee", Kind: basetypes.EdgeArgOf,
		SourceFile: "main.go", Line: 13,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	ResolveFileLocalBindings(em)

	if result.Edges[0].From != resolvedID {
		t.Fatalf("expected endpoint with unknown column to resolve, got %s", result.Edges[0].From)
	}
}
