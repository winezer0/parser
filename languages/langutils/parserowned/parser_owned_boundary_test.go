package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/tsemitter"
)

func TestApplySystemResolutionEvidenceMapsIndependentFacts(t *testing.T) {
	tests := []struct {
		name   string
		source system.EvidenceSource
		target basetypes.ToNode
		want   basetypes.ResolutionEvidence
	}{
		{name: "import", source: system.EvidenceImport, want: basetypes.EvidenceExplicitImport},
		{name: "runtime", source: system.EvidenceRuntime, want: basetypes.EvidenceRuntimeEnvironment},
		{name: "type inference", source: system.EvidenceTypeInference, want: basetypes.EvidenceReceiverType | basetypes.EvidenceTypeInference},
		{name: "package inference", source: system.EvidencePackageInference, want: basetypes.EvidenceModuleBinding},
		{name: "target receiver", target: basetypes.ToNode{TypeName: "Values"}, want: basetypes.EvidenceReceiverType | basetypes.EvidenceTypeInference},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			edge := &basetypes.Edge{}
			applySystemResolutionEvidence(edge, test.source, test.target)
			want := test.want | basetypes.EvidenceSystemCatalog
			if edge.ResolutionEvidence != want {
				t.Fatalf("resolution evidence = %d, want %d", edge.ResolutionEvidence, want)
			}
		})
	}
}

func TestSourceCreatedSystemNodeLaterValidatesAsTarget(t *testing.T) {
	unresolvedBuiltin := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "len", Language: basetypes.LanguageGo}.ToNodeID()
	resolvedBuiltin := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "len", SystemLayer: basetypes.SystemLayerBuiltin,
		Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	localID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "main", FilePath: "main.go", StartLine: 1,
		Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddNode(&basetypes.Node{ID: localID, Kind: basetypes.KindFunction, Name: "main", FilePath: "main.go", StartLine: 1, Language: basetypes.LanguageGo})
	result.AddEdge(&basetypes.Edge{From: unresolvedBuiltin, To: localID, Kind: basetypes.EdgeCalls})
	result.AddEdge(&basetypes.Edge{From: localID, To: resolvedBuiltin, Kind: basetypes.EdgeCalls})
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.go", Language: basetypes.LanguageGo, Result: result})

	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].ResolutionEvidence != basetypes.EvidenceNone {
		t.Fatalf("source creation changed target evidence: %#v", result.Edges[0])
	}
	if result.Edges[1].ResolutionEvidence&basetypes.EvidenceSystemCatalog == 0 {
		t.Fatalf("existing system target lacks catalog evidence: %#v", result.Edges[1])
	}
}

func TestMaterializeParserOwnedEndpointsKeepsCrossFileDynamicTargetUnresolved(t *testing.T) {
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "handler", FilePath: "app.ts",
		StartLine: 1, Language: basetypes.LanguageTypeScript, IsResolved: true,
	}.ToNodeID()

	cases := []struct {
		name string
		kind basetypes.EdgeKind
		to   basetypes.ToNode
	}{
		{
			name: "cross-file function",
			kind: basetypes.EdgeCalls,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindFunction, Name: "findUser", PkgName: "services/user",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
		{
			name: "first-party inherited type",
			kind: basetypes.EdgeExtends,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindType, Name: "BaseView", PkgName: "app/ui",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
		{
			name: "dynamic receiver method",
			kind: basetypes.EdgeCalls,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindMethod, Name: "render", TypeName: "Widget",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			targetID := tc.to.ToNodeID()
			result.AddEdge(&basetypes.Edge{
				From: callerID, To: targetID, Kind: tc.kind,
				SourceFile: "app.ts", Line: 2,
			})

			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "app.ts", FileID: "app.ts", Language: basetypes.LanguageTypeScript, Result: result})
			MaterializeParserOwnedEndpoints(em)

			if result.Edges[0].To != targetID {
				t.Fatalf("resolver-owned endpoint should remain unresolved: want %s, got %s", targetID, result.Edges[0].To)
			}
			if len(result.Nodes) != 0 {
				t.Fatalf("resolver-owned endpoint should not create parser-owned nodes: %#v", result.Nodes)
			}
		})
	}
}

func TestMaterializeParserOwnedEndpointsKeepsShadowedBuiltinUnresolved(t *testing.T) {
	targetID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "fetch", Language: basetypes.LanguageTypeScript}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddEdge(&basetypes.Edge{
		From: "source", To: targetID, Kind: basetypes.EdgeCalls,
		Meta: map[string]any{basetypes.MetaImportShadowed: true},
	})
	context := &basetypes.ParserContext{Module: &basetypes.ModuleContext{RuntimeEnvironment: basetypes.RuntimeBrowser}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Language: basetypes.LanguageTypeScript, Result: result, Context: context})

	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].To != targetID || len(result.Nodes) != 0 {
		t.Fatalf("shadowed target was materialized: edge=%#v nodes=%#v", result.Edges[0], result.Nodes)
	}
}

func TestMaterializeParserOwnedEndpointsScopesShadowingToTarget(t *testing.T) {
	fromID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "parseInt", Language: basetypes.LanguageTypeScript}.ToNodeID()
	targetID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "fetch", Language: basetypes.LanguageTypeScript}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddEdge(&basetypes.Edge{
		From: fromID, To: targetID, Kind: basetypes.EdgeCalls,
		Meta: map[string]any{basetypes.MetaImportShadowed: true},
	})
	context := &basetypes.ParserContext{Module: &basetypes.ModuleContext{RuntimeEnvironment: basetypes.RuntimeBrowser}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Language: basetypes.LanguageTypeScript, Result: result, Context: context})

	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].From == fromID {
		t.Fatalf("source endpoint was incorrectly shadowed: %#v", result.Edges[0])
	}
	if result.Edges[0].To != targetID {
		t.Fatalf("shadowed target was materialized: %#v", result.Edges[0])
	}
	if result.Edges[0].ResolutionEvidence != basetypes.EvidenceNone {
		t.Fatalf("source materialization changed target evidence: %d", result.Edges[0].ResolutionEvidence)
	}
}

func TestMaterializeParserOwnedEndpointsDoesNotPartiallyRewriteUnresolvedTarget(t *testing.T) {
	targetID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "fetch", Language: basetypes.LanguageTypeScript,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddEdge(&basetypes.Edge{From: "source", To: targetID, Kind: basetypes.EdgeReferences})
	context := &basetypes.ParserContext{Module: &basetypes.ModuleContext{RuntimeEnvironment: basetypes.RuntimeBrowser}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Language: basetypes.LanguageTypeScript, Result: result, Context: context})

	MaterializeParserOwnedEndpoints(em)

	if result.Edges[0].To != targetID {
		t.Fatalf("unmaterialized target identity changed: want %s, got %s", targetID, result.Edges[0].To)
	}
}

func TestMaterializeParserOwnedEndpointsPersistsSystemEvidence(t *testing.T) {
	targetID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "fetch", Language: basetypes.LanguageTypeScript,
	}.ToNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddEdge(&basetypes.Edge{From: "source", To: targetID, Kind: basetypes.EdgeCalls})
	context := &basetypes.ParserContext{Module: &basetypes.ModuleContext{RuntimeEnvironment: basetypes.RuntimeBrowser}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Language: basetypes.LanguageTypeScript, Result: result, Context: context})

	MaterializeParserOwnedEndpoints(em)

	want := basetypes.EvidenceSystemCatalog | basetypes.EvidenceRuntimeEnvironment
	if result.Edges[0].ResolutionEvidence&want != want {
		t.Fatalf("resolution evidence = %d, want bits %d", result.Edges[0].ResolutionEvidence, want)
	}
	firstID, firstEvidence, nodeCount := result.Edges[0].To, result.Edges[0].ResolutionEvidence, len(result.Nodes)
	MaterializeParserOwnedEndpoints(em)
	if result.Edges[0].To != firstID || result.Edges[0].ResolutionEvidence != firstEvidence || len(result.Nodes) != nodeCount {
		t.Fatalf("repeated materialization changed result: edge=%#v nodes=%d", result.Edges[0], len(result.Nodes))
	}
}
