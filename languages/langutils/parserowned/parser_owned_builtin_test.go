package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
	"github.com/winezer0/parser/tsemitter"
)

func TestMaterializeParserOwnedEndpointsCreatesBuiltinTypeNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fnID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "run", FilePath: "main.cpp",
		StartLine: 5, Language: basetypes.LanguageCpp, IsResolved: true,
	}.ToNodeID()
	typeID := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "std::string"}.ToNodeID()

	result.AddNode(&basetypes.Node{
		ID: fnID, Kind: basetypes.KindFunction, Name: "run",
		FilePath: "main.cpp", StartLine: 5, Language: basetypes.LanguageCpp,
	})
	result.AddEdge(&basetypes.Edge{
		From: fnID, To: typeID, Kind: basetypes.EdgeReturns,
		SourceFile: "main.cpp", Line: 5,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.cpp", FileID: "main.cpp", Language: basetypes.LanguageCpp, Result: result})
	MaterializeParserOwnedEndpoints(em)

	wantID := basetypes.ToNode{
		NodeKind: basetypes.KindType, Name: "std::string",
		PkgName: "string", QualName: "std::string", SystemLayer: basetypes.SystemLayerStdlib,
		Language: basetypes.LanguageCpp, IsResolved: true,
	}.ToNodeID()
	if result.Edges[0].To != wantID {
		t.Fatalf("builtin type endpoint mismatch: want %s, got %s", wantID, result.Edges[0].To)
	}
	requireSyntheticStdlibNode(t, result, wantID, basetypes.KindType)
}

func TestMaterializeParserOwnedEndpointsRejectsFunctionTypeEndpoint(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fnID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", FilePath: "main.cpp", StartLine: 5, Language: basetypes.LanguageCpp, IsResolved: true}.ToNodeID()
	invalidID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "std::string"}.ToNodeID()
	result.AddNode(&basetypes.Node{ID: fnID, Kind: basetypes.KindFunction, Name: "run", FilePath: "main.cpp", StartLine: 5, Language: basetypes.LanguageCpp})
	result.AddEdge(&basetypes.Edge{From: fnID, To: invalidID, Kind: basetypes.EdgeReturns, SourceFile: "main.cpp", Line: 5})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.cpp", FileID: "main.cpp", Language: basetypes.LanguageCpp, Result: result})
	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].To != invalidID {
		t.Fatalf("invalid type endpoint was rewritten: got %s", result.Edges[0].To)
	}
	if err := edgevalidation.Validate(result, result.Edges[0]); err == nil {
		t.Fatal("expected function-kind return endpoint to fail semantic validation")
	}
}

func TestMaterializeParserOwnedEndpointsMarksBuiltinType(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindVariable, Name: "count", FilePath: "main.go",
		StartLine: 3, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: callerID, Kind: basetypes.KindVariable, Name: "count",
		FilePath: "main.go", StartLine: 3, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: callerID,
		To:   basetypes.ToNode{NodeKind: basetypes.KindType, Name: "int", Language: basetypes.LanguageGo}.ToNodeID(),
		Kind: basetypes.EdgeTypedAs, SourceFile: "main.go", Line: 3,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if target.SystemLayer != basetypes.SystemLayerBuiltin || !target.IsResolved {
		t.Fatalf("expected Go builtin type endpoint, got %s", result.Edges[0].To)
	}
	node := findNode(result, result.Edges[0].To, basetypes.KindType)
	if node == nil || node.SystemLayer != basetypes.SystemLayerBuiltin || len(node.Meta) != 0 {
		t.Fatalf("expected builtin type namespace without marker metadata, got %#v", node)
	}
}

func TestMaterializeParserOwnedEndpointsAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "main", FilePath: "main.go",
		StartLine: 3, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddEdge(&basetypes.Edge{
		From: callerID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindFunction, Name: "len",
			Language: basetypes.LanguageGo, IsResolved: false,
		}.ToNodeID(),
		Kind: basetypes.EdgeCalls, SourceFile: "main.go", Line: 4,
	})

	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{RepoPrefix: "repo-a", WorkspaceID: "ws-1", ProjectID: "proj-1", ScopeID: "scope-1"},
		Module:    &basetypes.ModuleContext{Root: "/workspace/app", Language: basetypes.LanguageGo, ModuleName: "app"},
	}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result, Context: pc})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if target.ScopeID != "scope-1" {
		t.Fatalf("expected context in materialized endpoint, got %s", result.Edges[0].To)
	}
	node := findNode(result, result.Edges[0].To, basetypes.KindFunction)
	if node == nil || node.RepoPrefix != "repo-a" || node.Meta[basetypes.MetaModuleName] != "app" {
		t.Fatalf("expected context in materialized node, got %#v", node)
	}
}

func TestMaterializeParserOwnedEndpointsCreatesGoBuiltinFunctionNode(t *testing.T) {
	const filePath = "sample.go"
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	toID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "size", FilePath: filePath,
		StartLine: 2, StartCol: 1, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: toID, Kind: basetypes.KindLocal, Name: "size",
		FilePath: filePath, StartLine: 2, StartCol: 1, Language: basetypes.LanguageGo,
	})
	edge := &basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "len", Language: basetypes.LanguageGo}.ToNodeID(),
		To:   toID, Kind: basetypes.EdgeReturnsTo, SourceFile: filePath, Line: 2,
	}
	result.AddEdge(edge)

	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(edge.From)
	if !target.IsResolved || target.NodeKind != basetypes.KindFunction || target.Name != "len" || target.SystemLayer != basetypes.SystemLayerBuiltin {
		t.Fatalf("expected resolved Go builtin function endpoint, got %s", edge.From)
	}
	requireBuiltinNode(t, result, edge.From, basetypes.KindFunction)
}

func TestMaterializeParserOwnedEndpointsMaterializesBuiltinCall(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "main", FilePath: "main.go",
		StartLine: 3, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	calleeID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "len",
		Language: basetypes.LanguageGo, IsResolved: false,
	}.ToNodeID()
	result.AddEdge(&basetypes.Edge{
		From: callerID, To: calleeID, Kind: basetypes.EdgeCalls,
		SourceFile: "main.go", Line: 4,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if !target.IsResolved || target.NodeKind != basetypes.KindFunction || target.Name != "len" {
		t.Fatalf("call endpoint should resolve to builtin function: got %s", result.Edges[0].To)
	}
}

func TestMaterializeParserOwnedEndpointsKeepsUnqualifiedReceiverMethodUnresolved(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "trimmed", FilePath: "App.kt",
		StartLine: 8, Language: basetypes.LanguageKotlin, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "trimmed",
		FilePath: "App.kt", StartLine: 8, Language: basetypes.LanguageKotlin,
	})
	result.AddEdge(&basetypes.Edge{
		From: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "trim", Language: basetypes.LanguageKotlin}.ToNodeID(),
		To:   localID, Kind: basetypes.EdgeReturnsTo, SourceFile: "App.kt", Line: 8,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "App.kt", FileID: "App.kt", Language: basetypes.LanguageKotlin, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].From)
	if target.IsResolved || target.NodeKind != basetypes.KindFunction || target.Name != "trim" {
		t.Fatalf("expected unresolved Kotlin receiver method endpoint, got %s", result.Edges[0].From)
	}
}

func TestMaterializeParserOwnedEndpointsCreatesPythonAnyTypeNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindParam, Name: "value", FilePath: "sample.py",
		StartLine: 2, Language: basetypes.LanguagePython, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindParam, Name: "value",
		FilePath: "sample.py", StartLine: 2, Language: basetypes.LanguagePython,
	})
	result.AddEdge(&basetypes.Edge{
		From: localID,
		To:   basetypes.ToNode{NodeKind: basetypes.KindType, Name: "any", Language: basetypes.LanguagePython}.ToNodeID(),
		Kind: basetypes.EdgeTypedAs, SourceFile: "sample.py", Line: 2,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.py", FileID: "sample.py", Language: basetypes.LanguagePython, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != "any" || target.SystemLayer != basetypes.SystemLayerBuiltin {
		t.Fatalf("expected resolved Python any type endpoint, got %s", result.Edges[0].To)
	}
}

func TestMaterializeParserOwnedEndpointsCreatesPythonBuiltinExceptionTypeNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	funcID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "divide", FilePath: "sample.py",
		StartLine: 2, Language: basetypes.LanguagePython, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: funcID, Kind: basetypes.KindFunction, Name: "divide",
		FilePath: "sample.py", StartLine: 2, Language: basetypes.LanguagePython,
	})
	result.AddEdge(&basetypes.Edge{
		From: funcID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: "ValueError",
			Language: basetypes.LanguagePython, IsResolved: false,
		}.ToNodeID(),
		Kind: basetypes.EdgeThrows, SourceFile: "sample.py", Line: 4,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.py", FileID: "sample.py", Language: basetypes.LanguagePython, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != "ValueError" || target.SystemLayer != basetypes.SystemLayerBuiltin {
		t.Fatalf("expected resolved Python builtin exception type endpoint, got %s", result.Edges[0].To)
	}
	requireBuiltinNode(t, result, result.Edges[0].To, basetypes.KindType)
}

func TestMaterializeParserOwnedEndpointsCreatesTypeScriptGenericBuiltinTypeNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	funcID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "load", FilePath: "sample.ts",
		StartLine: 2, Language: basetypes.LanguageTypeScript, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: funcID, Kind: basetypes.KindFunction, Name: "load",
		FilePath: "sample.ts", StartLine: 2, Language: basetypes.LanguageTypeScript,
	})
	result.AddEdge(&basetypes.Edge{
		From: funcID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: "Promise<string>",
			Language: basetypes.LanguageTypeScript, IsResolved: false,
		}.ToNodeID(),
		Kind: basetypes.EdgeReturns, SourceFile: "sample.ts", Line: 2,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.ts", FileID: "sample.ts", Language: basetypes.LanguageTypeScript, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].To)
	if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != "Promise<string>" || target.SystemLayer != basetypes.SystemLayerBuiltin {
		t.Fatalf("expected resolved TypeScript generic builtin type endpoint, got %s", result.Edges[0].To)
	}
	requireBuiltinNode(t, result, result.Edges[0].To, basetypes.KindType)
}

func TestMaterializeParserOwnedEndpointsCreatesBuiltinConstructorTypeNode(t *testing.T) {
	tests := []struct {
		name     string
		lang     string
		typeName string
		kind     basetypes.NodeKind
	}{
		{name: "typescript_date_type_call", lang: basetypes.LanguageTypeScript, typeName: "Date", kind: basetypes.KindType},
		{name: "python_value_error_function_call", lang: basetypes.LanguagePython, typeName: "ValueError", kind: basetypes.KindFunction},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			funcID := basetypes.ToNode{
				NodeKind: basetypes.KindFunction, Name: "run", FilePath: "sample",
				StartLine: 1, Language: tc.lang, IsResolved: true,
			}.ToNodeID()
			result.AddNode(&basetypes.Node{
				ID: funcID, Kind: basetypes.KindFunction, Name: "run",
				FilePath: "sample", StartLine: 1, Language: tc.lang,
			})
			result.AddEdge(&basetypes.Edge{
				From: funcID,
				To: basetypes.ToNode{
					NodeKind: tc.kind, Name: tc.typeName,
					Language: tc.lang, IsResolved: false,
				}.ToNodeID(),
				Kind: basetypes.EdgeCalls, SourceFile: "sample", Line: 2,
			})

			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample", FileID: "sample", Language: tc.lang, Result: result})
			MaterializeParserOwnedEndpoints(em)

			target := basetypes.ToNodeFromID(result.Edges[0].To)
			if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != tc.typeName || target.SystemLayer != basetypes.SystemLayerBuiltin {
				t.Fatalf("expected resolved builtin constructor type endpoint, got %s", result.Edges[0].To)
			}
			requireBuiltinNode(t, result, result.Edges[0].To, basetypes.KindType)
		})
	}
}

func TestMaterializeParserOwnedEndpointsKeepsBarePythonDynamicMethodsUnresolved(t *testing.T) {
	tests := []struct {
		name   string
		method string
	}{
		{name: "dict_get_without_receiver_type", method: "get"},
		{name: "string_strip_without_receiver_type", method: "strip"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			localID := basetypes.ToNode{
				NodeKind: basetypes.KindLocal, Name: "value", FilePath: "sample.py",
				StartLine: 3, Language: basetypes.LanguagePython, IsResolved: true,
			}.ToNodeID()
			result.AddNode(&basetypes.Node{
				ID: localID, Kind: basetypes.KindLocal, Name: "value",
				FilePath: "sample.py", StartLine: 3, Language: basetypes.LanguagePython,
			})
			edge := &basetypes.Edge{
				From: basetypes.ToNode{
					NodeKind: basetypes.KindFunction, Name: tc.method,
					Language: basetypes.LanguagePython, IsResolved: false,
				}.ToNodeID(),
				To: localID, Kind: basetypes.EdgeValueFlow, SourceFile: "sample.py", Line: 3,
			}
			result.AddEdge(edge)

			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.py", FileID: "sample.py", Language: basetypes.LanguagePython, Result: result})
			MaterializeParserOwnedEndpoints(em)

			target := basetypes.ToNodeFromID(edge.From)
			if target.IsResolved {
				t.Fatalf("bare Python method %q should remain unresolved without receiver proof: %s", tc.method, edge.From)
			}
		})
	}
}

func TestMaterializeParserOwnedEndpointsKeepsGoTypeModifiersUnresolved(t *testing.T) {
	for _, modifier := range []string{"pointer", "slice"} {
		t.Run(modifier, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			localID := basetypes.ToNode{
				NodeKind: basetypes.KindLocal, Name: "value", FilePath: "sample.go",
				StartLine: 4, Language: basetypes.LanguageGo, IsResolved: true,
			}.ToNodeID()
			result.AddNode(&basetypes.Node{
				ID: localID, Kind: basetypes.KindLocal, Name: "value",
				FilePath: "sample.go", StartLine: 4, Language: basetypes.LanguageGo,
			})
			result.AddEdge(&basetypes.Edge{
				From: localID,
				To: basetypes.ToNode{
					NodeKind: basetypes.KindType, Name: modifier, Language: basetypes.LanguageGo,
				}.ToNodeID(),
				Kind: basetypes.EdgeTypedAs, SourceFile: "sample.go", Line: 4,
			})

			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.go", FileID: "sample.go", Language: basetypes.LanguageGo, Result: result})
			MaterializeParserOwnedEndpoints(em)

			target := basetypes.ToNodeFromID(result.Edges[0].To)
			if target.IsResolved || target.Name != modifier {
				t.Fatalf("expected unresolved Go type modifier endpoint, got %s", result.Edges[0].To)
			}
			if len(result.Nodes) != 1 {
				t.Fatalf("type modifier materialized an extra node: %#v", result.Nodes)
			}
		})
	}
}

func TestMaterializeParserOwnedEndpointsQualifiesGoStdlibType(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "request", FilePath: "sample.go",
		StartLine: 4, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "request",
		FilePath: "sample.go", StartLine: 4, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: localID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: "net/http.Request", PkgName: "net/http",
			Language: basetypes.LanguageGo,
		}.ToNodeID(),
		Kind: basetypes.EdgeTypedAs, SourceFile: "sample.go", Line: 4,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "sample.go", FileID: "sample.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	targetID := result.Edges[0].To
	target := findNode(result, targetID, basetypes.KindType)
	if target == nil {
		t.Fatalf("expected materialized stdlib type node for %s", targetID)
	}
	if target.PkgName != "net/http" || target.QualName != "net/http.Request" {
		t.Fatalf("unexpected stdlib type identity: package=%q qualified=%q", target.PkgName, target.QualName)
	}
}

// TestNativeParserOwnedEndpoints covers short provisional constants and builtin targets.
func TestNativeParserOwnedEndpoints(t *testing.T) {
	const filePath = "value.go"
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: filePath, Language: basetypes.LanguageGo})
	caller := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "size", StartLine: 1, StartCol: 1})
	result.AddNode(caller)
	literal := basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "sample", Language: basetypes.LanguageGo}
	literal.ID = literal.NativeNodeID()
	literalID := em.ToNodeID(literal)
	builtin := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "len", Language: basetypes.LanguageGo}
	builtin.ID = builtin.NativeNodeID()
	call := em.Edge(tsemitter.EdgeSpec{From: caller.ID, To: builtin, Kind: basetypes.EdgeCalls, Line: 2, SourceCol: 9})
	argument := em.Edge(tsemitter.EdgeSpec{From: literalID, To: builtin, Kind: basetypes.EdgeArgOf, Line: 2, SourceCol: 9})
	result.AddEdge(call)
	result.AddEdge(argument)

	MaterializeParserOwnedEndpoints(em)

	function := result.EdgeTargetIdentity(call)
	if !function.IsResolved || function.Name != "len" || function.SystemLayer != basetypes.SystemLayerBuiltin ||
		function.ArgCount == nil || function.ArgCount.String() != "1" || argument.To != call.To {
		t.Fatalf("builtin call and argument disagree: call=%+v argument=%+v", function, result.EdgeTargetIdentity(argument))
	}
	constant := result.EdgeSourceIdentity(argument)
	if !constant.IsResolved || constant.NodeKind != basetypes.KindConstant || constant.Name != literal.Name || len(result.ConstValues) != 1 {
		t.Fatalf("missing materialized constant: source=%+v values=%v", constant, result.ConstValues)
	}
	if call.UnresolvedTarget != nil || argument.UnresolvedSource != nil {
		t.Fatal("materialized endpoints still carry provisional identity facts")
	}
}
