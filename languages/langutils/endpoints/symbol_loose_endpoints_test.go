package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileSymbolEndpointsUsesCompatibleSameFileSymbol(t *testing.T) {
	const filePath = "sample.go"
	methodID := basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       "Load",
		FilePath:   filePath,
		StartLine:  10,
		StartCol:   1,
		TypeName:   "Service",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        methodID,
		Kind:      basetypes.KindMethod,
		Name:      "Load",
		FilePath:  filePath,
		StartLine: 10,
		StartCol:  1,
		TypeName:  "Service",
		Language:  basetypes.LanguageGo,
	})
	edge := &basetypes.Edge{
		From: methodID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindFunction,
			Name:     "Load",
			Language: basetypes.LanguageGo,
		}.ToNodeID(),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       20,
	}
	result.AddEdge(edge)

	ResolveFileSymbolEndpoints(em)

	if edge.To != methodID {
		t.Fatalf("expected compatible method endpoint, got %s", edge.To)
	}
}

func TestResolveFileSymbolEndpointsUsesSameFileInterfaceForTypeEndpoint(t *testing.T) {
	const filePath = "sample.go"
	interfaceID := basetypes.ToNode{
		NodeKind:   basetypes.KindInterface,
		Name:       "Reader",
		FilePath:   filePath,
		StartLine:  3,
		StartCol:   1,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        interfaceID,
		Kind:      basetypes.KindInterface,
		Name:      "Reader",
		FilePath:  filePath,
		StartLine: 3,
		StartCol:  1,
		Language:  basetypes.LanguageGo,
	})
	edge := &basetypes.Edge{
		From: interfaceID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType,
			Name:     "Reader",
			Language: basetypes.LanguageGo,
		}.ToNodeID(),
		Kind:       basetypes.EdgeReferences,
		SourceFile: filePath,
		Line:       4,
	}
	result.AddEdge(edge)

	ResolveFileSymbolEndpoints(em)

	if edge.To != interfaceID {
		t.Fatalf("expected interface endpoint, got %s", edge.To)
	}
}

func TestResolveFileSymbolEndpointsDoesNotLooselyBindReceiverMethodToFunction(t *testing.T) {
	const filePath = "sample.js"
	functionID := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       "add",
		FilePath:   filePath,
		StartLine:  1,
		Language:   basetypes.LanguageJavaScript,
		IsResolved: true,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageJavaScript, Result: result}
	result.AddNode(&basetypes.Node{
		ID: functionID, Kind: basetypes.KindFunction, Name: "add",
		FilePath: filePath, StartLine: 1, Language: basetypes.LanguageJavaScript,
	})
	methodTarget := basetypes.ToNode{
		NodeKind: basetypes.KindMethod,
		Name:     "add",
		TypeName: "*",
		Method:   "add",
		Language: basetypes.LanguageJavaScript,
	}.ToNodeID()
	edge := &basetypes.Edge{
		From: functionID, To: methodTarget, Kind: basetypes.EdgeCalls,
		SourceFile: filePath, Line: 8,
	}
	result.AddEdge(edge)

	ResolveFileSymbolEndpoints(em)

	if edge.To != methodTarget {
		t.Fatalf("method endpoint should not bind to same-name function: got %s", edge.To)
	}
}
