package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestMaterializeParserOwnedEndpointsKeepsStdPackageCallUnresolved(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "out", FilePath: "main.go",
		StartLine: 8, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "out",
		FilePath: "main.go", StartLine: 8, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: "CombinedOutput",
			PkgName: "os/exec", Language: basetypes.LanguageGo,
		}.ToNodeID(),
		To: localID, Kind: basetypes.EdgeReturnsTo, SourceFile: "main.go", Line: 8,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].From)
	if target.IsResolved || target.NodeKind != basetypes.KindMethod || target.Name != "CombinedOutput" || target.PkgName != "os/exec" {
		t.Fatalf("expected unresolved Go std package method endpoint, got %s", result.Edges[0].From)
	}
	if len(result.Nodes) != 1 {
		t.Fatalf("unexpected parser-owned std node: %#v", result.Nodes)
	}
}

func TestMaterializeParserOwnedEndpointsCreatesGoStdPackageVariableNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	dateID := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: "Date", PkgName: goPkgTime,
		Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: dateID, Kind: basetypes.KindMethod, Name: "Date",
		PkgName: goPkgTime, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: basetypes.ToNode{
			NodeKind: basetypes.KindFunction, Name: goVarUTC,
			PkgName: goPkgTime, Language: basetypes.LanguageGo,
		}.ToNodeID(),
		To: dateID, Kind: basetypes.EdgeArgOf, SourceFile: "main.go", Line: 12,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].From)
	if !target.IsResolved || target.NodeKind != basetypes.KindVariable || target.Name != goVarUTC || target.PkgName != goPkgTime {
		t.Fatalf("expected resolved Go std package variable endpoint, got %s", result.Edges[0].From)
	}
	requireStdNode(t, result, result.Edges[0].From, basetypes.KindVariable)
}

func TestMaterializeParserOwnedEndpointsCreatesGoQueryGetNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindLocal, Name: "cmd", FilePath: "main.go",
		StartLine: 13, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: localID, Kind: basetypes.KindLocal, Name: "cmd",
		FilePath: "main.go", StartLine: 13, Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: goMethodGet,
			Method: goMethodGet, Language: basetypes.LanguageGo,
		}.ToNodeID(),
		To: localID, Kind: basetypes.EdgeReturnsTo, SourceFile: "main.go", Line: 13,
		Meta: map[string]any{basetypes.MetaSemanticCategory: semanticQueryGet},
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(result.Edges[0].From)
	if !target.IsResolved || target.NodeKind != basetypes.KindMethod || target.Name != goMethodGet || target.PkgName != goPkgNetURL || target.TypeName != goTypeURLVals {
		t.Fatalf("expected resolved Go query Get endpoint, got %s", result.Edges[0].From)
	}
	node := requireStdNode(t, result, result.Edges[0].From, basetypes.KindMethod)
	if node.QualName != "net/url.Values.Get" {
		t.Fatalf("query Get qual name mismatch: %s", node.QualName)
	}
}

func TestMaterializeParserOwnedEndpointsDoesNotMaterializeGenericStdArgOfSelector(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	calleeID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "OpenFile", PkgName: "os",
		Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	fromID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "ModePerm",
		PkgName: "os", Language: basetypes.LanguageGo,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: calleeID, Kind: basetypes.KindFunction, Name: "OpenFile",
		PkgName: "os", Language: basetypes.LanguageGo,
	})
	result.AddEdge(&basetypes.Edge{
		From: fromID, To: calleeID, Kind: basetypes.EdgeArgOf,
		SourceFile: "main.go", Line: 9,
	})

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].From != fromID {
		t.Fatalf("generic std selector arg_of should remain unresolved: got %s", result.Edges[0].From)
	}
}
