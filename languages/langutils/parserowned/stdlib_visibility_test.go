package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestImportedStdlibTypeRequiresImportEvidence(t *testing.T) {
	tests := []struct {
		name         string
		imports      []basetypes.ImportBindingFact
		wantResolved bool
	}{
		{name: "missing import"},
		{name: "matching import", imports: []basetypes.ImportBindingFact{{ImportPath: "java/util/List", ImportedName: "List"}}, wantResolved: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{ImportBindingFacts: test.imports}
			result.AddEdge(&basetypes.Edge{From: "source", To: basetypes.ToNode{NodeKind: basetypes.KindType, Name: "List", Language: basetypes.LanguageJava}.ToNodeID(), Kind: basetypes.EdgeTypedAs})
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "Main.java", Language: basetypes.LanguageJava, Result: result})
			MaterializeParserOwnedEndpoints(em)
			target := basetypes.ToNodeFromID(result.Edges[0].To)
			if target.IsResolved != test.wantResolved {
				t.Fatalf("resolved = %v, want %v: %s", target.IsResolved, test.wantResolved, result.Edges[0].To)
			}
			if test.wantResolved && (target.PkgName != "java.util" || target.QualName != "java.util.List") {
				t.Fatalf("canonical imported target = %#v", target)
			}
		})
	}
}

func TestRuntimeGlobalRequiresMatchingEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		runtime     basetypes.RuntimeEnvironment
		wantPackage string
	}{
		{name: "unknown runtime"},
		{name: "node runtime", runtime: basetypes.RuntimeNode},
		{name: "browser runtime", runtime: basetypes.RuntimeBrowser, wantPackage: "web"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			result.AddEdge(&basetypes.Edge{From: "source", To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "fetch", Language: basetypes.LanguageJavaScript}.ToNodeID(), Kind: basetypes.EdgeCalls})
			pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{RuntimeEnvironment: test.runtime}}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "app.js", Language: basetypes.LanguageJavaScript, Result: result, Context: pc})
			MaterializeParserOwnedEndpoints(em)
			target := basetypes.ToNodeFromID(result.Edges[0].To)
			if target.PkgName != test.wantPackage {
				t.Fatalf("runtime package = %q, want %q", target.PkgName, test.wantPackage)
			}
			if test.wantPackage != "" && target.QualName != "web.fetch" {
				t.Fatalf("runtime canonical identity = %q", target.QualName)
			}
			if test.wantPackage != "" {
				if !target.IsResolved || target.SystemLayer != basetypes.SystemLayerStdlib || len(result.Nodes) != 1 || result.Nodes[0].ID != result.Edges[0].To {
					t.Fatalf("runtime global was not fully materialized: target=%#v nodes=%#v", target, result.Nodes)
				}
			}
		})
	}
}

func TestResolvedSystemTargetWithoutNodeIsMaterialized(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	targetID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "println", PkgName: "std", QualName: "std::println",
		SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust, IsResolved: true,
	}.ToNodeID()
	result.AddEdge(&basetypes.Edge{From: "source", To: targetID, Kind: basetypes.EdgeCalls})
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.rs", Language: basetypes.LanguageRust, Result: result})
	MaterializeParserOwnedEndpoints(em)
	if len(result.Nodes) != 1 || result.Edges[0].To != result.Nodes[0].ID {
		t.Fatalf("resolved target was not materialized: edge=%#v nodes=%#v", result.Edges[0], result.Nodes)
	}
	if result.Edges[0].ResolutionEvidence&basetypes.EvidenceSystemCatalog == 0 {
		t.Fatalf("resolved target did not retain catalog evidence: %#v", result.Edges[0])
	}
}

func TestExistingResolvedSystemTargetRetainsEvidence(t *testing.T) {
	target := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "println", PkgName: "std", QualName: "std::println",
		SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust, IsResolved: true,
	}
	targetID := target.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddNode(&basetypes.Node{
		ID: targetID, Kind: basetypes.KindFunction, Name: "println", PkgName: "std",
		SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust,
	})
	result.AddEdge(&basetypes.Edge{From: "source", To: targetID, Kind: basetypes.EdgeCalls})
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.rs", Language: basetypes.LanguageRust, Result: result})

	MaterializeParserOwnedEndpoints(em)

	if len(result.Nodes) != 1 || result.Edges[0].ResolutionEvidence&basetypes.EvidenceSystemCatalog == 0 {
		t.Fatalf("existing target evidence mismatch: edge=%#v nodes=%#v", result.Edges[0], result.Nodes)
	}
}

func TestExistingInvalidSystemTargetDoesNotGainEvidence(t *testing.T) {
	targetID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "missing", PkgName: "std",
		SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust, IsResolved: true,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddNode(&basetypes.Node{ID: targetID, Kind: basetypes.KindFunction, Name: "missing", PkgName: "std", SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust})
	result.AddEdge(&basetypes.Edge{From: "source", To: targetID, Kind: basetypes.EdgeCalls})
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.rs", Language: basetypes.LanguageRust, Result: result})

	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].ResolutionEvidence != basetypes.EvidenceNone {
		t.Fatalf("invalid identity gained evidence: %#v", result.Edges[0])
	}
}
