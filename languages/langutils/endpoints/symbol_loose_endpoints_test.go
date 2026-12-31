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
	}.InitToNodeID()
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
		}.InitToNodeID(),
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
	}.InitToNodeID()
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
		}.InitToNodeID(),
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
	}.InitToNodeID()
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
	}.InitToNodeID()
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

// TestCallableSymbolCompatible keeps ambiguous same-name calls unresolved.
func TestCallableSymbolCompatible(t *testing.T) {
	one, three := basetypes.ExactArity(1), basetypes.ExactArity(3)
	method := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "run", TypeName: "Wrapper", ArgCount: &one, IsResolved: true}.InitToNodeID()
	for _, test := range []struct {
		name   string
		target basetypes.ToNode
		edge   *basetypes.Edge
		want   bool
	}{
		{"incompatible arity", basetypes.ToNode{NodeKind: basetypes.KindFunction, ArgCount: &three}, nil, false},
		{"edge arity", basetypes.ToNode{NodeKind: basetypes.KindMethod}, &basetypes.Edge{Kind: basetypes.EdgeCalls, ArgCount: &three}, false},
		{"unproved method", basetypes.ToNode{NodeKind: basetypes.KindFunction, ArgCount: &one}, &basetypes.Edge{Meta: map[string]any{basetypes.MetaCalleeTarget: "callee"}}, false},
		{"known receiver", basetypes.ToNode{NodeKind: basetypes.KindFunction, ArgCount: &one}, &basetypes.Edge{Meta: map[string]any{basetypes.MetaCalleeTarget: "callee", basetypes.MetaReceiverType: "Wrapper"}}, true},
		{"different receiver", basetypes.ToNode{NodeKind: basetypes.KindMethod, ArgCount: &one}, &basetypes.Edge{Meta: map[string]any{basetypes.MetaReceiverType: "Client"}}, false},
		{"unknown arity", basetypes.ToNode{NodeKind: basetypes.KindMethod}, nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := callableSymbolCompatible(test.target, basetypes.ToNodeFromID(method), test.edge); got != test.want {
				t.Fatalf("callableSymbolCompatible() = %t, want %t", got, test.want)
			}
		})
	}
}
