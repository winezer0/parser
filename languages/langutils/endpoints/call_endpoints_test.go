package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileCallableEndpointsUsesReceiverType(t *testing.T) {
	const filePath = "app.kt"
	methodID := callableMethodID(filePath, "App", "create", 6)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageKotlin, Result: result}
	result.AddNode(callableMethodNode(methodID, filePath, "App", "create", 6))
	edge := &basetypes.Edge{
		From: callableFunctionID(filePath, "main", 10),
		To: basetypes.ToNode{
			NodeKind: basetypes.KindMethod,
			TypeName: "App",
			Method:   "create",
			Language: basetypes.LanguageKotlin,
		}.InitToNodeID(),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       11,
	}
	result.AddEdge(edge)

	ResolveFileCallableEndpoints(em)

	if edge.To != methodID {
		t.Fatalf("expected receiver method endpoint, got %s", edge.To)
	}
}

// TestResolveNativeCallableEndpoints checks both local resolution paths with opaque node identities.
func TestResolveNativeCallableEndpoints(t *testing.T) {
	for _, resolver := range []struct {
		name string
		run  func(*tsemitter.NodeEmitter)
	}{
		{"callable", ResolveFileCallableEndpoints},
		{"symbol", ResolveFileSymbolEndpoints},
	} {
		t.Run(resolver.name, func(t *testing.T) {
			const filePath = "native.ts"
			method := &basetypes.Node{
				Kind: basetypes.KindMethod, Name: "run", TypeName: "Worker", PkgName: "local",
				FilePath: filePath, StartLine: 3, Language: basetypes.LanguageTypeScript,
				ArgCount: basetypes.ArityPtr(basetypes.ExactArity(1)),
			}
			method.ID = method.IdentityTarget().NativeNodeID()
			result := &basetypes.ExtractionResult{}
			result.AddNode(method)
			emitter := &tsemitter.NodeEmitter{FilePath: filePath, Language: method.Language, Result: result}
			target := basetypes.ToNode{
				NodeKind: method.Kind, Name: method.Name, TypeName: method.TypeName, Language: method.Language,
			}
			for i, test := range []struct {
				packageName string
				arity       int
			}{
				{"local", 1},
				{"other", 1},
				{"local", 2},
			} {
				target.PkgName = test.packageName
				target.ArgCount = basetypes.ArityPtr(basetypes.ExactArity(test.arity))
				target.ID = target.NativeNodeID()
				edge := &basetypes.Edge{From: method.ID, Kind: basetypes.EdgeCalls, SourceFile: filePath, Line: i + 8}
				edge.SetTarget(target)
				result.AddEdge(edge)
			}

			resolver.run(emitter)

			if edge := result.Edges[0]; edge.To != method.ID || edge.HasUnresolvedTarget() {
				t.Fatalf("compatible target did not resolve to the emitted node: %+v", edge)
			}
			for _, edge := range result.Edges[1:] {
				if !edge.HasUnresolvedTarget() || edge.To == method.ID {
					t.Fatalf("incompatible virtual target resolved: %+v", edge)
				}
				if err := edge.ValidateUnresolvedTarget(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestResolveFileCallableEndpointsUsesLocalTypeForDottedCall(t *testing.T) {
	const filePath = "app.kt"
	methodID := callableMethodID(filePath, "App", "transform", 6)
	localID := callableLocalID(filePath, "app", 10)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageKotlin, Result: result}
	result.AddNode(callableMethodNode(methodID, filePath, "App", "transform", 6))
	result.AddNode(callableLocalNode(localID, filePath, "app", 10))
	result.AddEdge(&basetypes.Edge{
		From: localID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType,
			Name:     "App",
			Language: basetypes.LanguageKotlin,
		}.InitToNodeID(),
		Kind:       basetypes.EdgeTypedAs,
		SourceFile: filePath,
		Line:       10,
	})
	callEdge := &basetypes.Edge{
		From: callableFunctionID(filePath, "main", 9),
		To: basetypes.ToNode{
			NodeKind: basetypes.KindFunction,
			Name:     "app.transform",
			Language: basetypes.LanguageKotlin,
		}.InitToNodeID(),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       11,
	}
	result.AddEdge(callEdge)

	ResolveFileCallableEndpoints(em)

	if callEdge.To != methodID {
		t.Fatalf("expected dotted local receiver method endpoint, got %s", callEdge.To)
	}
}

func TestResolveFileCallableEndpointsRewritesCallResultSource(t *testing.T) {
	const filePath = "app.kt"
	methodID := callableMethodID(filePath, "App", "create", 6)
	localID := callableLocalID(filePath, "app", 10)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageKotlin, Result: result}
	result.AddNode(callableMethodNode(methodID, filePath, "App", "create", 6))
	result.AddNode(callableLocalNode(localID, filePath, "app", 10))
	edge := &basetypes.Edge{
		From: basetypes.ToNode{
			NodeKind: basetypes.KindFunction,
			Name:     "create",
			Language: basetypes.LanguageKotlin,
		}.InitToNodeID(),
		To:         localID,
		Kind:       basetypes.EdgeReturnsTo,
		SourceFile: filePath,
		Line:       10,
		Meta: map[string]any{
			basetypes.MetaReceiverType: "App",
		},
	}
	result.AddEdge(edge)

	ResolveFileCallableEndpoints(em)

	if edge.From != methodID {
		t.Fatalf("expected call-result source endpoint, got %s", edge.From)
	}
}

func TestResolveFileCallableEndpointsRewritesCallTargetFromSameLineResult(t *testing.T) {
	const filePath = "app.kt"
	methodID := callableMethodID(filePath, "App", "create", 6)
	localID := callableLocalID(filePath, "app", 10)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageKotlin, Result: result}
	result.AddNode(callableMethodNode(methodID, filePath, "App", "create", 6))
	result.AddNode(callableLocalNode(localID, filePath, "app", 10))
	result.AddEdge(&basetypes.Edge{
		From:       methodID,
		To:         localID,
		Kind:       basetypes.EdgeReturnsTo,
		SourceFile: filePath,
		Line:       10,
	})
	callEdge := &basetypes.Edge{
		From: callableFunctionID(filePath, "main", 9),
		To: basetypes.ToNode{
			NodeKind: basetypes.KindMethod,
			TypeName: "*",
			Method:   "create",
			Language: basetypes.LanguageKotlin,
		}.InitToNodeID(),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       10,
	}
	result.AddEdge(callEdge)

	ResolveFileCallableEndpoints(em)

	if callEdge.To != methodID {
		t.Fatalf("expected call target endpoint from same-line result source, got %s", callEdge.To)
	}
}

func TestResolveFileCallableEndpointsKeepsAmbiguousMethodCallUnresolved(t *testing.T) {
	const filePath = "app.cs"
	firstID := callableMethodID(filePath, "Box", "convert", 6)
	secondID := callableMethodID(filePath, "Box", "convert", 7)
	localID := callableLocalID(filePath, "result", 10)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageCSharp, Result: result}
	result.AddNode(callableMethodNode(firstID, filePath, "Box", "convert", 6))
	result.AddNode(callableMethodNode(secondID, filePath, "Box", "convert", 7))
	result.AddNode(callableLocalNode(localID, filePath, "result", 10))
	result.AddEdge(&basetypes.Edge{
		From:       firstID,
		To:         localID,
		Kind:       basetypes.EdgeReturnsTo,
		SourceFile: filePath,
		Line:       10,
	})
	callEdge := &basetypes.Edge{
		From: callableFunctionID(filePath, "run", 9),
		To: basetypes.ToNode{
			NodeKind: basetypes.KindMethod,
			TypeName: "Box",
			Method:   "convert",
			Language: basetypes.LanguageCSharp,
		}.InitToNodeID(),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       10,
	}
	result.AddEdge(callEdge)

	ResolveFileCallableEndpoints(em)

	if basetypes.IsResolvedTarget(callEdge.To) {
		t.Fatalf("ambiguous method call resolved to %s", callEdge.To)
	}
}

func callableMethodID(filePath, receiver, method string, line int) string {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       method,
		FilePath:   filePath,
		StartLine:  line,
		StartCol:   1,
		TypeName:   receiver,
		Language:   basetypes.LanguageKotlin,
		IsResolved: true,
	}.InitToNodeID()
}

func callableMethodNode(id, filePath, receiver, method string, line int) *basetypes.Node {
	return &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindMethod,
		Name:      method,
		FilePath:  filePath,
		StartLine: line,
		StartCol:  1,
		TypeName:  receiver,
		Language:  basetypes.LanguageKotlin,
	}
}

func callableFunctionID(filePath, name string, line int) string {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       name,
		FilePath:   filePath,
		StartLine:  line,
		StartCol:   1,
		Language:   basetypes.LanguageKotlin,
		IsResolved: true,
	}.InitToNodeID()
}

func callableLocalID(filePath, name string, line int) string {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       name,
		FilePath:   filePath,
		StartLine:  line,
		StartCol:   1,
		Language:   basetypes.LanguageKotlin,
		IsResolved: true,
	}.InitToNodeID()
}

func callableLocalNode(id, filePath, name string, line int) *basetypes.Node {
	return &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindLocal,
		Name:      name,
		FilePath:  filePath,
		StartLine: line,
		StartCol:  1,
		Language:  basetypes.LanguageKotlin,
	}
}
