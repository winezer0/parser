package basetypes

import (
	"strings"
	"testing"
)

func parserContextFixture() *ParserContext {
	return &ParserContext{
		Workspace: &WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-a",
			WorkspaceID: "ws-1",
			ProjectID:   "proj-1",
		},
		Module: &ModuleContext{
			Root:       "/workspace/app",
			Language:   "go",
			ModuleName: "example/app",
		},
	}
}

func TestApplyParserContextToNodeFillsFieldsAndMeta(t *testing.T) {
	node := &Node{Name: "Run", Kind: KindFunction, Meta: map[string]any{MetaModuleName: "custom"}}

	ApplyParserContextToNode(node, parserContextFixture())

	if node.RepoPrefix != "repo-a" || node.WorkspaceID != "ws-1" || node.ProjectID != "proj-1" {
		t.Fatalf("node context fields = (%q, %q, %q)", node.RepoPrefix, node.WorkspaceID, node.ProjectID)
	}
	if node.Meta[MetaModuleName] != "custom" {
		t.Fatalf("expected existing module_name meta to be preserved")
	}
	if node.Meta[MetaModuleRoot] != "/workspace/app" || node.Meta[MetaWorkspaceRoot] != "/workspace" {
		t.Fatalf("expected parser context meta to be filled, got %#v", node.Meta)
	}
}

func TestApplyParserContextToToNodeAffectsGeneratedID(t *testing.T) {
	toNode := ToNode{Name: "Run", NodeKind: KindFunction, FilePath: "main.go", StartLine: 2, IsResolved: true}

	ApplyParserContextToToNode(&toNode, parserContextFixture())
	id := toNode.ToNodeID()

	for _, marker := range []string{"[RepoPrefix:repo-a]", "[WorkspaceID:ws-1]", "[ProjectID:proj-1]"} {
		if !strings.Contains(id, marker) {
			t.Fatalf("expected id %q to contain %q", id, marker)
		}
	}
}

func TestNodeEmitterNewNodeAppliesParserContext(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	em.PkgName = "main"

	id := em.Result.AddNode(em.Node(NodeSpec{Kind: KindFunction, Name: "Run", StartLine: 2, StartCol: 1, EndLine: 4, EndCol: 1, TypeName: "", Meta: nil, ArgCount: nil}))

	if len(result.Nodes) != 1 {
		t.Fatalf("expected one node, got %d", len(result.Nodes))
	}
	node := result.Nodes[0]
	if node.ID != id || node.RepoPrefix != "repo-a" || node.Meta[MetaModuleLanguage] != "go" {
		t.Fatalf("unexpected node context: id=%q node=%#v", id, node)
	}
	if !strings.Contains(id, "[RepoPrefix:repo-a]") {
		t.Fatalf("expected generated id to contain repo prefix, got %q", id)
	}
}

func TestNodeEmitterPrepareNodeKeepsExistingID(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	node := &Node{ID: "custom-id", Kind: KindFunction, Name: "Run"}

	id := em.Result.AddNode(em.PrepareNode(node))

	if id != "custom-id" || node.ID != "custom-id" {
		t.Fatalf("expected existing id to be preserved, got %q/%q", id, node.ID)
	}
	if node.RepoPrefix != "repo-a" || node.Meta[MetaModuleName] != "example/app" {
		t.Fatalf("expected node context fields/meta, got %#v", node)
	}
}

func TestNodeEmitterInitNodeIDAppliesParserContext(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	em.PkgName = "main"
	node := &Node{Kind: KindImport, Name: "fmt", StartLine: 1}

	id := em.PrepareNode(node).ID

	if node.ID != id || !strings.Contains(id, "[WorkspaceID:ws-1]") {
		t.Fatalf("expected context-aware node id, got %q node=%#v", id, node)
	}
	if node.RepoPrefix != "repo-a" || node.Meta[MetaProjectID] != "proj-1" {
		t.Fatalf("expected parser context fields/meta, got %#v", node)
	}
}

func TestNodeEmitterToNodeIDAppliesParserContext(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()

	id := ToNodeIDWithContext(ToNode{NodeKind: KindImport, Name: "fmt", IsResolved: false}, em.Context)

	if !strings.Contains(id, "[RepoPrefix:repo-a]") || !strings.Contains(id, "[ProjectID:proj-1]") {
		t.Fatalf("expected context-aware ToNode ID, got %q", id)
	}
}

func TestNodeEmitterNewEdgeAppliesParserContext(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()

	em.Result.AddEdge(em.Edge(EdgeSpec{From: "from-id", To: ToNode{Name: "Target", NodeKind: KindFunction, IsResolved: false}, Kind: EdgeCalls, Line: 3}))

	if len(result.Edges) != 1 {
		t.Fatalf("expected one edge, got %d", len(result.Edges))
	}
	edge := result.Edges[0]
	if !strings.Contains(edge.To, "[WorkspaceID:ws-1]") || edge.Meta[MetaModuleRoot] != "/workspace/app" {
		t.Fatalf("expected edge To/meta context, got to=%q meta=%#v", edge.To, edge.Meta)
	}
}

func TestNodeEmitterPrepareEdgeAppliesContextToUnresolvedTo(t *testing.T) {
	result := &ExtractionResult{}
	em := NewNodeEmitter(nil, "main.go", "file-id", "go", result)
	em.Context = parserContextFixture()
	originalTo := ToNode{Name: "Target", NodeKind: KindFunction, IsResolved: false}.ToNodeID()
	edge := &Edge{From: "from-id", To: originalTo, Kind: EdgeCalls}

	em.Result.AddEdge(em.PrepareEdge(edge))

	if edge.To == originalTo {
		t.Fatalf("expected PrepareEdge to enrich unresolved To, got unchanged %q", edge.To)
	}
	if !strings.Contains(edge.To, "[RepoPrefix:repo-a]") {
		t.Fatalf("expected enriched To to contain repo prefix, got %q", edge.To)
	}
	if edge.SourceFile != "main.go" || edge.Meta[MetaWorkspaceID] != "ws-1" {
		t.Fatalf("expected source file and context meta, got source=%q meta=%#v", edge.SourceFile, edge.Meta)
	}
}

func TestExtractionResultDoesNotApplyParserContextFallback(t *testing.T) {
	result := &ExtractionResult{}
	node := &Node{ID: "stable-id", Kind: KindFunction, Name: "Run"}
	edge := &Edge{From: "from-id", To: ToNode{Name: "Target", NodeKind: KindFunction, IsResolved: false}.ToNodeID(), Kind: EdgeCalls, SourceFile: "main.go", Line: 1}

	result.AddNode(node)
	result.AddEdge(edge)

	if node.ID != "stable-id" || node.RepoPrefix != "" {
		t.Fatalf("expected AddNode to only append prepared nodes, got %#v", node)
	}
	if strings.Contains(edge.To, "[WorkspaceID:ws-1]") {
		t.Fatalf("expected AddEdge not to enrich unresolved To, got %q", edge.To)
	}
	if edge.Meta != nil {
		t.Fatalf("expected AddEdge not to fill context meta, got %#v", edge.Meta)
	}
}

func TestApplyParserContextToEdgeKeepsResolvedTo(t *testing.T) {
	resolvedTo := ToNode{
		ID:         "NODE::[function]::[Target]::[main.go]::[1]::[1]",
		IsResolved: true,
	}.ToNodeID()
	edge := &Edge{From: "from-id", To: resolvedTo, Kind: EdgeCalls}

	ApplyParserContextToEdge(edge, parserContextFixture())

	if edge.To != resolvedTo {
		t.Fatalf("expected resolved To to stay unchanged, got %q want %q", edge.To, resolvedTo)
	}
	if edge.Meta[MetaRepoPrefix] != "repo-a" {
		t.Fatalf("expected edge meta context, got %#v", edge.Meta)
	}
}
