package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileFieldEndpointsUsesReceiverType(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	methodID := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: "Read", FilePath: "model.go",
		StartLine: 8, TypeName: "User", Language: basetypes.LanguageGo, IsResolved: true,
	}.InitToNodeID()
	fieldID := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "Name", FilePath: "model.go",
		StartLine: 3, TypeName: "User", Language: basetypes.LanguageGo, IsResolved: true,
	}.InitToNodeID()
	fieldTarget := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "Name", IsResolved: false,
	}.InitToNodeID()

	result.AddNode(&basetypes.Node{
		ID: fieldID, Kind: basetypes.KindField, Name: "Name",
		FilePath: "model.go", StartLine: 3, TypeName: "User", Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: methodID, To: fieldTarget, Kind: basetypes.EdgeReads,
		SourceFile: "model.go", Line: 9,
		Meta: map[string]any{
			basetypes.MetaReceiverType: "User",
		},
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "model.go", FileID: "model.go", Language: basetypes.LanguageGo, Result: result})
	ResolveFileFieldEndpoints(em)

	if result.Edges[0].To != fieldID {
		t.Fatalf("field endpoint mismatch: want %s, got %s", fieldID, result.Edges[0].To)
	}
}

// TestResolveNativeFieldEndpoints reads the receiver from the actual owning method.
func TestResolveNativeFieldEndpoints(t *testing.T) {
	const filePath = "native.ts"
	result := &basetypes.ExtractionResult{}
	add := func(kind basetypes.NodeKind, name, receiver string) string {
		node := &basetypes.Node{Kind: kind, Name: name, TypeName: receiver, FilePath: filePath, Language: basetypes.LanguageTypeScript}
		node.ID = node.IdentityTarget().NativeNodeID()
		return result.AddNode(node)
	}
	owner := add(basetypes.KindMethod, "read", "Actual")
	field := add(basetypes.KindField, "value", "Actual")
	add(basetypes.KindField, "value", "Other")

	target := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "value", TypeName: "this"}
	target.ID = target.NativeNodeID()
	read := &basetypes.Edge{From: owner, Kind: basetypes.EdgeReads, SourceFile: filePath, Line: 4}
	read.SetTarget(target)
	dynamic := &basetypes.Edge{From: owner, Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: 5,
		Meta: map[string]any{basetypes.MetaDynamicKeyKind: basetypes.DynamicKeyUnknown}}
	dynamic.SetTarget(target)
	result.AddEdge(read)
	result.AddEdge(dynamic)

	emitter := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageTypeScript, Result: result}
	ResolveFileFieldEndpoints(emitter)
	if read.To != field || read.HasUnresolvedTarget() {
		t.Fatalf("read did not resolve to the owning method's field: %+v", read)
	}
	if dynamic.To != target.ID || !dynamic.HasUnresolvedTarget() || len(result.Nodes) != 3 {
		t.Fatalf("dynamic field acquired a declaration: %+v", dynamic)
	}
}

// TestResolveFileFieldEndpointsRejectsMismatchedReceiver keeps unique names from overriding receiver evidence.
func TestResolveFileFieldEndpointsRejectsMismatchedReceiver(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fieldID := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "x", FilePath: "model.js", StartLine: 1, TypeName: "A", Language: basetypes.LanguageJavaScript, IsResolved: true}.InitToNodeID()
	result.AddNode(&basetypes.Node{ID: fieldID, Kind: basetypes.KindField, Name: "x", FilePath: "model.js", StartLine: 1, TypeName: "A", Language: basetypes.LanguageJavaScript})
	unknown := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "x", TypeName: "p", IsResolved: false}.InitToNodeID()
	edge := &basetypes.Edge{From: "caller", To: unknown, Kind: basetypes.EdgeWrites, SourceFile: "model.js", Line: 2}
	result.AddEdge(edge)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "model.js", FileID: "model.js", Language: basetypes.LanguageJavaScript, Result: result})
	ResolveFileFieldEndpoints(em)
	if edge.To != unknown {
		t.Fatalf("mismatched receiver resolved to %q, want %q", edge.To, unknown)
	}
}

// TestResolveFileFieldEndpointsKeepsDynamicKeyUnresolved rejects parser-owned placeholder fields.
func TestResolveFileFieldEndpointsKeepsDynamicKeyUnresolved(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	methodID := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "run", FilePath: "box.js", StartLine: 2, TypeName: "Box", Language: basetypes.LanguageJavaScript, IsResolved: true}.InitToNodeID()
	dynamic := basetypes.ToNode{NodeKind: basetypes.KindField, Name: "[key]", TypeName: "Box", Language: basetypes.LanguageJavaScript, IsResolved: false}.InitToNodeID()
	edge := &basetypes.Edge{From: methodID, To: dynamic, Kind: basetypes.EdgeWrites, SourceFile: "box.js", Line: 3, Meta: map[string]any{basetypes.MetaDynKey: "key", basetypes.MetaDynamicKeyKind: string(basetypes.DynamicKeyUnknown)}}
	result.AddEdge(edge)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "box.js", FileID: "box.js", Language: basetypes.LanguageJavaScript, Result: result})
	ResolveFileFieldEndpoints(em)
	if edge.To != dynamic || len(result.Nodes) != 0 {
		t.Fatalf("dynamic key acquired a concrete field: target=%q nodes=%#v", edge.To, result.Nodes)
	}
}

func TestResolveFileFieldEndpointsRewritesSameLineValueSource(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	methodID := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: "Read", FilePath: "model.go",
		StartLine: 8, TypeName: "User", Language: basetypes.LanguageGo, IsResolved: true,
	}.InitToNodeID()
	fieldID := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "Name", FilePath: "model.go",
		StartLine: 3, TypeName: "User", Language: basetypes.LanguageGo, IsResolved: true,
	}.InitToNodeID()
	readTarget := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "Name", TypeName: "User", IsResolved: false,
	}.InitToNodeID()
	valueSource := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "Name", QualName: "*", IsResolved: false,
	}.InitToNodeID()

	result.AddNode(&basetypes.Node{
		ID: fieldID, Kind: basetypes.KindField, Name: "Name",
		FilePath: "model.go", StartLine: 3, TypeName: "User", Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: methodID, To: readTarget, Kind: basetypes.EdgeReads,
		SourceFile: "model.go", Line: 9,
	})
	result.AddEdge(&basetypes.Edge{
		From: valueSource, To: methodID, Kind: basetypes.EdgeValueFlow,
		SourceFile: "model.go", Line: 9,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "model.go", FileID: "model.go", Language: basetypes.LanguageGo, Result: result})
	ResolveFileFieldEndpoints(em)

	if result.Edges[1].From != fieldID {
		t.Fatalf("field value source mismatch: want %s, got %s", fieldID, result.Edges[1].From)
	}
}

func TestResolveFileFieldEndpointsUsesSelfReceiverFromMethod(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	methodID := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: "setPort", FilePath: "config.js",
		StartLine: 8, TypeName: "ServiceConfig", Language: basetypes.LanguageJavaScript, IsResolved: true,
	}.InitToNodeID()
	fieldID := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "port", FilePath: "config.js",
		StartLine: 3, TypeName: "ServiceConfig", Language: basetypes.LanguageJavaScript, IsResolved: true,
	}.InitToNodeID()
	result.AddNode(&basetypes.Node{
		ID: fieldID, Kind: basetypes.KindField, Name: "port",
		FilePath: "config.js", StartLine: 3, TypeName: "ServiceConfig", Language: basetypes.LanguageJavaScript,
	})
	edge := &basetypes.Edge{
		From: methodID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField, Name: "port", TypeName: "this",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeReads,
		SourceFile: "config.js",
		Line:       9,
	}
	result.AddEdge(edge)

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "config.js", FileID: "config.js", Language: basetypes.LanguageJavaScript, Result: result})
	ResolveFileFieldEndpoints(em)

	if edge.To != fieldID {
		t.Fatalf("self field endpoint mismatch: want %s, got %s", fieldID, edge.To)
	}
}

func TestResolveFileFieldEndpointsRewritesSameLineValueTarget(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	methodID := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: "__init__", FilePath: "config.py",
		StartLine: 5, TypeName: "ConfigReader", Language: basetypes.LanguagePython, IsResolved: true,
	}.InitToNodeID()
	fieldID := basetypes.ToNode{
		NodeKind: basetypes.KindField, Name: "port", FilePath: "config.py",
		StartLine: 6, TypeName: "ConfigReader", Language: basetypes.LanguagePython, IsResolved: true,
	}.InitToNodeID()
	result.AddNode(&basetypes.Node{
		ID: fieldID, Kind: basetypes.KindField, Name: "port",
		FilePath: "config.py", StartLine: 6, TypeName: "ConfigReader", Language: basetypes.LanguagePython,
	})
	result.AddEdge(&basetypes.Edge{
		From: methodID, To: fieldID, Kind: basetypes.EdgeWrites,
		SourceFile: "config.py", Line: 6,
	})
	flow := &basetypes.Edge{
		From: basetypes.ToNode{
			NodeKind: basetypes.KindConstant, Name: "8080", FilePath: "config.py",
			StartLine: 6, Language: basetypes.LanguagePython, IsResolved: true,
		}.InitToNodeID(),
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField, Name: "port", TypeName: "self",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeValueFlow,
		SourceFile: "config.py",
		Line:       6,
	}
	result.AddEdge(flow)

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "config.py", FileID: "config.py", Language: basetypes.LanguagePython, Result: result})
	ResolveFileFieldEndpoints(em)

	if flow.To != fieldID {
		t.Fatalf("field value target mismatch: want %s, got %s", fieldID, flow.To)
	}
}
