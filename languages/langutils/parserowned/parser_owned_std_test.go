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

// TestStdGlobalEndpointsKeepCanonicalIdentity covers catalog variables reaching argument source materialization.
func TestStdGlobalEndpointsKeepCanonicalIdentity(t *testing.T) {
	for _, test := range []struct{ pkg, name, qualified string }{
		{"io", "EOF", "io.EOF"},
		{"time", "UTC", "time.UTC"},
		{"net/http", "DefaultTransport", "net/http.DefaultTransport"},
	} {
		t.Run(test.qualified, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			callee := &basetypes.Node{Kind: basetypes.KindFunction, Name: "consume", FilePath: "main.go", Language: basetypes.LanguageGo}
			callee.InitNodeID()
			result.AddNode(callee)
			unresolved := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: test.name, PkgName: test.pkg, Language: basetypes.LanguageGo}.ToNodeID()
			for i := 0; i < 2; i++ {
				result.AddEdge(&basetypes.Edge{From: unresolved, To: callee.ID, Kind: basetypes.EdgeArgOf, SourceFile: "main.go", Line: 3 + i})
			}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
			MaterializeParserOwnedEndpoints(em)
			expected := basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: test.name, PkgName: test.pkg, QualName: test.qualified, Language: basetypes.LanguageGo, SystemLayer: basetypes.SystemLayerStdlib, IsResolved: true}.ToNodeID()
			for _, edge := range result.Edges {
				if edge.From != expected {
					t.Fatalf("source identity=%s, want %s", edge.From, expected)
				}
			}
			node := requireStdNode(t, result, expected, basetypes.KindVariable)
			if node.QualName != test.qualified || node.FilePath != "" {
				t.Fatalf("external identity was lost: %+v", node)
			}
			MaterializeParserOwnedEndpoints(em)
			if len(result.Nodes) != 2 {
				t.Fatalf("repeated materialization duplicated the global: %d nodes", len(result.Nodes))
			}
		})
	}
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
