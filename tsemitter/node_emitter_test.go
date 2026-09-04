package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	"strings"
	"testing"
)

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

	for _, marker := range []string{"[ScopeID:scope-1]"} {
		if !strings.Contains(id, marker) {
			t.Fatalf("expected id %q to contain %q", id, marker)
		}
	}
}

func TestNodeEmitterNewNodeAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	em.PkgName = "main"

	id := em.Result.AddNode(em.Node(NodeSpec{Kind: basetypes.KindFunction, Name: "Run", StartLine: 2, StartCol: 1, EndLine: 4, EndCol: 1, TypeName: "", Meta: nil, ArgCount: nil}))

	if len(result.Nodes) != 1 {
		t.Fatalf("expected one node, got %d", len(result.Nodes))
	}
	node := result.Nodes[0]
	if node.ID != id || node.RepoPrefix != "repo-a" || node.Meta[basetypes.MetaModuleLanguage] != "go" {
		t.Fatalf("unexpected node context: id=%q node=%#v", id, node)
	}
	if !strings.Contains(id, "[ScopeID:scope-1]") {
		t.Fatalf("expected generated id to contain scope ID, got %q", id)
	}
}

func TestNodeEmitterPrepareNodeRegeneratesCanonicalID(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	node := &basetypes.Node{ID: "custom-id", Kind: basetypes.KindFunction, Name: "Run"}

	id := em.Result.AddNode(em.PrepareNode(node))

	parsed := basetypes.ToNodeFromID(id)
	if id == "custom-id" || node.ID != id || parsed.Name != "Run" || parsed.ScopeID != "scope-1" {
		t.Fatalf("expected canonical id to be regenerated, got %q/%q", id, node.ID)
	}
	if node.RepoPrefix != "repo-a" || node.Meta[basetypes.MetaModuleName] != "example/app" {
		t.Fatalf("expected node context fields/meta, got %#v", node)
	}
}

func TestNodeEmitterInitNodeIDAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	em.PkgName = "main"
	node := &basetypes.Node{Kind: basetypes.KindImport, Name: "fmt", StartLine: 1}

	id := em.PrepareNode(node).ID

	if node.ID != id || !strings.Contains(id, "[ScopeID:scope-1]") {
		t.Fatalf("expected context-aware node id, got %q node=%#v", id, node)
	}
	if node.RepoPrefix != "repo-a" || node.ProjectID != "proj-1" || node.Meta[basetypes.MetaProjectID] != nil {
		t.Fatalf("expected parser context fields without duplicate scope meta, got %#v", node)
	}
}

func TestNodeEmitterToNodeIDAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()

	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindImport, Name: "fmt", IsResolved: false}, em.Context)

	if !strings.Contains(id, "[ScopeID:scope-1]") {
		t.Fatalf("expected context-aware ToNode ID, got %q", id)
	}
}

func TestNodeEmitterNewEdgeAppliesParserContext(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()

	em.Result.AddEdge(em.Edge(EdgeSpec{From: "from-id", To: basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: false}, Kind: basetypes.EdgeCalls, Line: 3}))

	if len(result.Edges) != 1 {
		t.Fatalf("expected one edge, got %d", len(result.Edges))
	}
	edge := result.Edges[0]
	if !strings.Contains(edge.To, "[ScopeID:scope-1]") || edge.Meta[basetypes.MetaModuleRoot] != "/workspace/app" {
		t.Fatalf("expected edge To/meta context, got to=%q meta=%#v", edge.To, edge.Meta)
	}
}

func TestNodeEmitterEdgeSpecCarriesVia(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)

	edge := em.Edge(EdgeSpec{
		From: "from-id", To: basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: true},
		Kind: basetypes.EdgeCalls, Line: 3, Vias: []string{basetypes.ViaGRPCStub},
	})

	if len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaGRPCStub {
		t.Fatalf("edge Vias = %#v, want %q", edge.Vias, basetypes.ViaGRPCStub)
	}
}

func TestNodeEmitterPrepareEdgeAppliesContextToUnresolvedTo(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	originalTo := basetypes.ToNode{Name: "Target", NodeKind: basetypes.KindFunction, IsResolved: false}.ToNodeID()
	edge := &basetypes.Edge{From: "from-id", To: originalTo, Kind: basetypes.EdgeCalls}

	em.Result.AddEdge(em.PrepareEdge(edge))

	if edge.To == originalTo {
		t.Fatalf("expected PrepareEdge to enrich unresolved To, got unchanged %q", edge.To)
	}
	if !strings.Contains(edge.To, "[ScopeID:scope-1]") {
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
