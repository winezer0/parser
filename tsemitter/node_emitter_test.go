package tsemitter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestNativeResolvedReferencePreservesID keeps ID-only references linked to their declaration.
func TestNativeResolvedReferencePreservesID(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{
		FilePath: "module.go", Language: basetypes.LanguageGo, Result: result, Context: parserContextFixture(),
	})
	node := emitter.Node(NodeSpec{Kind: basetypes.KindFunction, Name: "call", OwnedByCurrentModule: true})
	node.ID = node.IdentityTarget().NativeNodeID()
	arity := basetypes.ArityPtr(basetypes.ExactArity(2))
	reference := basetypes.ToNode{ID: node.ID, IsResolved: true, ArgCount: arity}
	edge := emitter.Edge(EdgeSpec{From: "caller", To: reference, Kind: basetypes.EdgeCalls, Line: 5})
	require.Equal(t, node.ID, edge.To)
	require.Equal(t, node.ID, emitter.ToNodeID(reference))
	require.Equal(t, arity, edge.ArgCount)
	require.Nil(t, edge.SyntheticTarget)
	require.False(t, edge.HasUnresolvedTarget())

	require.Equal(t, node.ID, result.AddNode(node))
	require.Equal(t, node.IdentityTarget(), result.EdgeTargetIdentity(edge))
}

// TestNativeSyntheticEdgeContext fills missing identity fields without applying them to a declaration reference.
func TestNativeSyntheticEdgeContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "event.go", Language: basetypes.LanguageGo, Result: result, Context: parserContextFixture()})
	target := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "/ready", IsResolved: true}
	target.ID = target.NativeNodeID()
	edge := emitter.Edge(EdgeSpec{From: "caller", To: target, Kind: basetypes.EdgeEmits, Line: 4})
	projected := edge.TargetIdentity()
	require.Equal(t, emitter.ScopeID(), projected.ScopeID)
	require.Equal(t, basetypes.LanguageGo, projected.Language)
	require.Equal(t, projected.NativeNodeID(), edge.To)
	require.NotEqual(t, target.ID, edge.To)

	ready := &basetypes.Node{Kind: target.NodeKind, Name: target.Name}
	ready.ID = ready.IdentityTarget().NativeNodeID()
	require.Equal(t, ready.ID, result.AddNode(ready))
	reference := emitter.Edge(EdgeSpec{From: "caller", To: ready.IdentityTarget(), Kind: basetypes.EdgeEmits, Line: 4})
	require.Equal(t, ready.ID, reference.To)
}

// TestSameUnresolvedInvocationTargetTreatsWildcardAsUnknown matches parser placeholders without weakening known scope conflicts.
func TestSameUnresolvedInvocationTargetTreatsWildcardAsUnknown(t *testing.T) {
	wildcard := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "build", TypeName: "*", Language: basetypes.LanguageKotlin, ScopeID: "scope", IsResolved: false}.InitToNodeID()
	concrete := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "build", TypeName: "Builder", Language: basetypes.LanguageKotlin, ScopeID: "scope", IsResolved: false}.InitToNodeID()
	foreignScope := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "build", TypeName: "Builder", Language: basetypes.LanguageKotlin, ScopeID: "other", IsResolved: false}.InitToNodeID()

	require.True(t, sameUnresolvedInvocationTarget(basetypes.ToNodeFromID(wildcard), basetypes.ToNodeFromID(concrete)))
	require.True(t, sameUnresolvedInvocationTarget(basetypes.ToNodeFromID(concrete), basetypes.ToNodeFromID(wildcard)))
	require.False(t, sameUnresolvedInvocationTarget(basetypes.ToNodeFromID(wildcard), basetypes.ToNodeFromID(foreignScope)))
}

func parserContextFixture() *basetypes.ParserContext {
	return &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-a",
			WorkspaceID: "ws-1",
			ProjectID:   "proj-1",
			ScopeID:     "scope-1",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/app",
			Language:   "go",
			ModuleName: "example/app",
		},
	}
}

func TestNodeEmitterEdgeUsesTargetResolutionState(t *testing.T) {
	cases := []struct {
		name   string
		to     basetypes.ToNode
		origin string
	}{
		{name: "resolved target", to: basetypes.ToNodeFromID("NODE::[local]::[value]::[main.go]::[4]::[8]::[Language:go]"), origin: basetypes.OriginASTResolved},
		{name: "unresolved target", to: basetypes.ToNodeFromID("UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]"), origin: basetypes.OriginASTInferredFallback},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			edge := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "", Language: basetypes.LanguageGo, Result: nil}).Edge(EdgeSpec{From: "source", To: tc.to, Kind: basetypes.EdgeValueFlow, Line: 4})
			if edge.To != tc.to.ToNodeID() || edge.Origin != tc.origin {
				t.Fatalf("edge = %#v, want target=%q origin=%q", edge, tc.to.ToNodeID(), tc.origin)
			}
		})
	}
}

// TestNodeEmitterReturnBindingOrigin grades complete bindings without upgrading opaque results.
func TestNodeEmitterReturnBindingOrigin(t *testing.T) {
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "flow.go", Language: basetypes.LanguageGo, Result: &basetypes.ExtractionResult{}})
	callee := emitter.Node(NodeSpec{Kind: basetypes.KindFunction, Name: "read"})
	value := emitter.Node(NodeSpec{Kind: basetypes.KindLocal, Name: "value"})
	emitter.Result.AddNode(callee)
	emitter.Result.AddNode(value)
	for _, candidate := range []bool{false, true} {
		meta := map[string]any{basetypes.MetaCallerCallable: "owner", basetypes.MetaCalleeTarget: callee.ID,
			basetypes.MetaReturnsToCall: true, basetypes.MetaReturnPosition: 0}
		want := basetypes.OriginASTResolved
		if candidate {
			meta[basetypes.MetaCandidate] = true
			meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionOpaqueCall
			want = basetypes.OriginASTInferred
		}
		edge := emitter.Edge(EdgeSpec{From: callee.ID, To: value.IdentityTarget(), Kind: basetypes.EdgeReturnsTo,
			Origin: basetypes.OriginASTInferred, Line: 4, SourceCol: 8, Meta: meta})
		require.Equal(t, callee.ID, edge.From)
		require.Equal(t, value.ID, edge.To)
		require.True(t, emitter.Result.EndpointIdentity(edge.From).IsResolved)
		require.True(t, emitter.Result.EndpointIdentity(edge.To).IsResolved)
		if edge.Origin != want {
			t.Fatalf("candidate=%t origin=%q, want %q, fact=%+v", candidate, edge.Origin, want, basetypes.DataflowFactFromEdge(edge))
		}
	}
}

func TestNodeEmitterEdgeMergesMetadata(t *testing.T) {
	edge := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "", Language: basetypes.LanguageGo, Result: nil}).Edge(EdgeSpec{
		To:   basetypes.ToNodeFromID("UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]"),
		Meta: map[string]any{"custom": "value"},
	})
	if edge.Meta["custom"] != "value" || edge.Meta[basetypes.MetaSynthetic] != true || edge.Meta[basetypes.MetaResolverReason] != basetypes.ResolverReasonUnresolvedTarget {
		t.Fatalf("edge metadata = %#v", edge.Meta)
	}
}

func TestNodeEmitterEdgeAppliesTargetClassification(t *testing.T) {
	em := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "", Language: basetypes.LanguageGo, Result: nil})
	classification := basetypes.ImportTargetClassification(basetypes.ModuleStandardLibrary)
	edge := em.Edge(EdgeSpec{
		From: "file-id", To: basetypes.ToNode{NodeKind: basetypes.KindModule, Name: "fmt", IsResolved: false},
		Kind:           basetypes.EdgeDependsOnModule,
		Classification: classification,
		Meta:           map[string]any{basetypes.MetaPath: "fmt"},
	})

	if edge.TargetModuleClass != basetypes.ModuleStandardLibrary || edge.ResolutionState != basetypes.ResolutionExternal || edge.TargetRelation != basetypes.RelationExternalModule {
		t.Fatalf("edge classification = %#v", edge)
	}
	if edge.Meta[basetypes.MetaPath] != "fmt" {
		t.Fatalf("edge metadata = %#v", edge.Meta)
	}
}

func TestApplyParserContextToNodeFillsFieldsAndMeta(t *testing.T) {
	node := &basetypes.Node{Name: "Run", Kind: basetypes.KindFunction, Meta: map[string]any{basetypes.MetaModuleName: "custom"}}

	basetypes.ApplyParserContextToNode(node, parserContextFixture())

	if node.RepoPrefix != "repo-a" || node.WorkspaceID != "ws-1" || node.ProjectID != "proj-1" {
		t.Fatalf("node context fields = (%q, %q, %q)", node.RepoPrefix, node.WorkspaceID, node.ProjectID)
	}
	if node.Meta[basetypes.MetaModuleName] != "custom" {
		t.Fatalf("expected existing module_name meta to be preserved")
	}
	if node.Meta[basetypes.MetaModuleRoot] != "/workspace/app" || node.Meta[basetypes.MetaWorkspaceRoot] != "/workspace" {
		t.Fatalf("expected parser context meta to be filled, got %#v", node.Meta)
	}
}

func TestApplyParserContextToToNodeAffectsGeneratedID(t *testing.T) {
	toNode := basetypes.ToNode{Name: "Run", NodeKind: basetypes.KindFunction, FilePath: "main.go", StartLine: 2, IsResolved: true}

	basetypes.ApplyParserContextToToNode(&toNode, parserContextFixture())
	id := toNode.ToNodeID()

	unscoped := toNode
	unscoped.ScopeID = ""
	require.NotEqual(t, unscoped.NativeNodeID(), id)
	require.Equal(t, "scope-1", toNode.ScopeID)
	require.Equal(t, toNode.NativeNodeID(), id)
}

func TestNodeEmitterNewNodeAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})
	em.PkgName = "main"

	id := em.Result.AddNode(em.Node(NodeSpec{Kind: basetypes.KindFunction, Name: "Run", StartLine: 2, StartCol: 1, EndLine: 4, EndCol: 1, TypeName: "", Meta: nil, ArgCount: nil}))

	if len(result.Nodes) != 1 {
		t.Fatalf("expected one node, got %d", len(result.Nodes))
	}
	node := result.Nodes[0]
	if node.ID != id || node.RepoPrefix != "repo-a" || node.Meta[basetypes.MetaModuleLanguage] != "go" {
		t.Fatalf("unexpected node context: id=%q node=%#v", id, node)
	}
	require.Equal(t, "scope-1", node.ScopeID)
	require.True(t, node.HasNativeIdentity())
}

func TestNodeEmitterNodeBuildsCanonicalID(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})
	node := em.Node(NodeSpec{Kind: basetypes.KindFunction, Name: "Run"})

	id := em.Result.AddNode(node)

	parsed := result.EndpointIdentity(id)
	if id == "custom-id" || node.ID != id || parsed.Name != "Run" || parsed.ScopeID != "scope-1" {
		t.Fatalf("expected canonical id to be regenerated, got %q/%q", id, node.ID)
	}
	if node.RepoPrefix != "repo-a" || node.Meta[basetypes.MetaModuleName] != "example/app" {
		t.Fatalf("expected node context fields/meta, got %#v", node)
	}
}

func TestNodeEmitterNodeIDAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})
	em.PkgName = "main"
	node := em.Node(NodeSpec{Kind: basetypes.KindModule, Name: "fmt", StartLine: 1})

	id := node.ID

	if !node.HasNativeIdentity() || node.ScopeID != "scope-1" {
		t.Fatalf("expected context-aware node id, got %q node=%#v", id, node)
	}
	if node.RepoPrefix != "repo-a" || node.ProjectID != "proj-1" || node.Meta[basetypes.MetaProjectID] != nil {
		t.Fatalf("expected parser context fields without duplicate scope meta, got %#v", node)
	}
}

func TestNodeEmitterToNodeIDAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})

	id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindModule, Name: "fmt", IsResolved: false})

	target := result.EndpointIdentity(id)
	require.Equal(t, "scope-1", target.ScopeID)
	require.Equal(t, target.NativeNodeID(), target.ID)
}

func TestNodeEmitterNewEdgeAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})

	em.Result.AddEdge(em.Edge(EdgeSpec{From: "from-id", To: basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: false}, Kind: basetypes.EdgeCalls, Line: 3}))

	if len(result.Edges) != 1 {
		t.Fatalf("expected one edge, got %d", len(result.Edges))
	}
	edge := result.Edges[0]
	if edge.TargetIdentity().ScopeID != "scope-1" || edge.Meta[basetypes.MetaModuleRoot] != "/workspace/app" {
		t.Fatalf("expected edge To/meta context, got to=%q meta=%#v", edge.To, edge.Meta)
	}
}

func TestNodeEmitterEdgeSpecCarriesVia(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file-id", Language: "go", Result: result})

	edge := em.Edge(EdgeSpec{
		From: "from-id", To: basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: true},
		Kind: basetypes.EdgeCalls, Line: 3, Vias: []string{basetypes.ViaGRPCStub},
	})

	if len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaGRPCStub {
		t.Fatalf("edge Vias = %#v, want %q", edge.Vias, basetypes.ViaGRPCStub)
	}
}

func TestNodeEmitterEdgeSpecCarriesSourceFile(t *testing.T) {
	em := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "caller.go", FileID: "", Language: basetypes.LanguageGo, Result: nil})
	edge := em.Edge(EdgeSpec{
		From:       "from-id",
		To:         basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: true},
		Kind:       basetypes.EdgeCalls,
		Line:       7,
		SourceFile: "generated/target.go",
	})

	if edge.SourceFile != "generated/target.go" {
		t.Fatalf("edge SourceFile = %q, want %q", edge.SourceFile, "generated/target.go")
	}
}

func TestNodeEmitterEdgeDoesNotTreatTargetColumnAsSourceOccurrence(t *testing.T) {
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "caller.go", Language: basetypes.LanguageGo})
	for _, kind := range []basetypes.EdgeKind{basetypes.EdgeCalls, basetypes.EdgeSpawns, basetypes.EdgeProvides, basetypes.EdgeReads, basetypes.EdgeWrites, basetypes.EdgeValueFlow, basetypes.EdgeArgOf, basetypes.EdgeReturnsTo} {
		t.Run(string(kind), func(t *testing.T) {
			edge := em.Edge(EdgeSpec{
				From: "from-id", Kind: kind, Line: 7,
				To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Target", FilePath: "caller.go", StartLine: 7, StartCol: 13},
			})
			if edge.SourceCol != 0 {
				t.Fatalf("edge SourceCol = %d, want independent source occurrence", edge.SourceCol)
			}
		})
	}
}

func TestNodeEmitterSpecsCarryStaticFields(t *testing.T) {
	em := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "caller.go", FileID: "", Language: basetypes.LanguageGo, Result: nil})
	em.PkgName = "caller"

	node := em.Node(NodeSpec{
		Kind: basetypes.KindFunction, Name: "Target", FilePath: "generated/target.go",
		Language: basetypes.LanguageJava, PkgName: "generated", QualName: "generated.Target",
		Ecosys: "spring", Version: "1.0", ModuleClass: basetypes.ModuleDependency,
		ResolutionState: basetypes.ResolutionExternal, DeclarationOrigin: basetypes.DeclarationGenerated,
		SystemLayer: basetypes.SystemLayerStdlib,
	})
	if node.FilePath != "generated/target.go" || node.Language != basetypes.LanguageJava || node.PkgName != "generated" || node.QualName != "generated.Target" || node.Ecosys != "spring" || node.Version != "1.0" || node.ModuleClass != basetypes.ModuleDependency || node.ResolutionState != basetypes.ResolutionExternal || node.DeclarationOrigin != basetypes.DeclarationGenerated || node.SystemLayer != basetypes.SystemLayerStdlib {
		t.Fatalf("node static fields were not carried by NodeSpec: %#v", node)
	}

	edge := em.Edge(EdgeSpec{
		From: "caller", To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeCalls,
		Classification: basetypes.TargetClassification{
			ModuleClass: basetypes.ModuleDependency, State: basetypes.ResolutionExternal,
			Relation: basetypes.RelationExternalModule, Evidence: basetypes.EvidenceExplicitImport,
			Boundary: basetypes.CallBoundaryRPC,
		}, SourceFile: "generated/target.go", Line: 8, SourceCol: 13,
		Origin: basetypes.OriginASTResolved, CrossRepo: true, Alias: "run",
	})
	if edge.TargetModuleClass != basetypes.ModuleDependency || edge.ResolutionState != basetypes.ResolutionExternal || edge.TargetRelation != basetypes.RelationExternalModule || edge.ResolutionEvidence != basetypes.EvidenceExplicitImport || edge.SourceFile != "generated/target.go" || edge.SourceCol != 13 || edge.Origin != basetypes.OriginASTResolved || !edge.CrossRepo || edge.Alias != "run" || edge.CallBoundaryKind != basetypes.CallBoundaryRPC {
		t.Fatalf("edge static fields were not carried by EdgeSpec: %#v", edge)
	}
}

func TestNodeEmitterNodePreservesExplicitID(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "main.go", Language: basetypes.LanguageGo, Result: result})
	expected := basetypes.ToNode{
		NodeKind: basetypes.KindParam, Name: "value", FilePath: "main.go",
		StartLine: 3, PosIndex: 1, Language: basetypes.LanguageGo, IsResolved: false,
	}.ToNodeID()

	node := em.Node(NodeSpec{
		ID: expected, Kind: basetypes.KindParam, Name: "value", FilePath: "main.go",
		StartLine: 3, Language: basetypes.LanguageGo,
	})
	if node.ID != expected {
		t.Fatalf("Node ID = %q, want explicit ID %q", node.ID, expected)
	}
}

func TestNodeEmitterEdgeAppliesContextToUnresolvedTo(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", FileID: "file-id", Language: "go", Result: result, Context: parserContextFixture()})
	toNode := basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: false}
	edge := em.Edge(EdgeSpec{From: "from-id", To: toNode, Kind: basetypes.EdgeCalls})

	em.Result.AddEdge(edge)

	if edge.TargetIdentity().ScopeID != "scope-1" {
		t.Fatalf("expected enriched To to contain scope ID, got %q", edge.To)
	}
	if edge.SourceFile != "main.go" || edge.Meta[basetypes.MetaWorkspaceID] != "ws-1" {
		t.Fatalf("expected source file and context meta, got source=%q meta=%#v", edge.SourceFile, edge.Meta)
	}
}

func TestExtractionResultDoesNotApplyParserContextFallback(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{ID: "stable-id", Kind: basetypes.KindFunction, Name: "Run"}
	edge := &basetypes.Edge{From: "from-id", To: basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: false}.ToNodeID(), Kind: basetypes.EdgeCalls, SourceFile: "main.go", Line: 1}

	result.AddNode(node)
	result.AddEdge(edge)

	if node.ID != "stable-id" || node.RepoPrefix != "" {
		t.Fatalf("expected AddNode to only append prepared nodes, got %#v", node)
	}
	if strings.Contains(edge.To, "[ScopeID:scope-1]") {
		t.Fatalf("expected AddEdge not to enrich unresolved To, got %q", edge.To)
	}
	if edge.Meta != nil {
		t.Fatalf("expected AddEdge not to fill context meta, got %#v", edge.Meta)
	}
}

func TestApplyParserContextToEdgeKeepsResolvedTo(t *testing.T) {
	resolvedTo := basetypes.ToNode{
		ID:         "NODE::[function]::[Target]::[main.go]::[1]::[1]",
		IsResolved: true,
	}.ToNodeID()
	edge := &basetypes.Edge{From: "from-id", To: resolvedTo, Kind: basetypes.EdgeCalls}

	basetypes.ApplyParserContextToEdge(edge, parserContextFixture())

	if edge.To != resolvedTo {
		t.Fatalf("expected resolved To to stay unchanged, got %q want %q", edge.To, resolvedTo)
	}
	if edge.Meta[basetypes.MetaRepoPrefix] != "repo-a" {
		t.Fatalf("expected edge meta context, got %#v", edge.Meta)
	}
}
