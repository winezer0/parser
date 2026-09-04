package pipeline

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

type contextProbeHandler struct {
	seen     *basetypes.ParserContext
	stageCtx *basetypes.HandlerCtx
}

func (h *contextProbeHandler) Language() string { return "go" }

func (h *contextProbeHandler) Extensions() []string { return []string{".go"} }

func (h *contextProbeHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }

func (h *contextProbeHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.seen = em.ContextSnapshot()
	em.Result.AddNode(&basetypes.Node{
		ID: "probe-function", Kind: basetypes.KindFunction, Name: "probe",
		FilePath: em.FilePath, StartLine: 2, EndLine: 4,
	})
}

func (h *contextProbeHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.stageCtx = ctx
}

func TestRunWithContextPassesParserContextToEmitter(t *testing.T) {
	handler := &contextProbeHandler{}
	pipeline := NewExtractPipeline(handler)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{Root: "/workspace", RepoPrefix: "repo-a", WorkspaceID: "ws-1", ProjectID: "proj-1", ScopeID: "scope-1"},
		Module: &basetypes.ModuleContext{
			Root:         "/workspace/app",
			Language:     "go",
			ModuleName:   "example/app",
			Dependencies: map[string]string{"github.com/acme/lib": "v1.0.0"},
		},
	}

	result, err := pipeline.Run("main.go", []byte("package main\n"), pc)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Fatal("expected extraction result")
	}
	if handler.seen == pc || handler.seen.Workspace.ScopeID != pc.Workspace.ScopeID {
		t.Fatal("expected an isolated parser context snapshot in NodeEmitter")
	}
	fileNode := result.Nodes[0]
	if fileNode.RepoPrefix != "repo-a" || fileNode.WorkspaceID != "ws-1" || fileNode.ProjectID != "proj-1" {
		t.Fatalf("expected file node context fields, got %#v", fileNode)
	}
	if fileNode.Meta[basetypes.MetaModuleName] != "example/app" || fileNode.Meta[basetypes.MetaWorkspaceRoot] != "/workspace" {
		t.Fatalf("expected file node context meta, got %#v", fileNode.Meta)
	}
	if !strings.Contains(fileNode.ID, "[ScopeID:scope-1]") {
		t.Fatalf("expected file node id to include context, got %q", fileNode.ID)
	}
}

func TestRunKeepsNilParserContext(t *testing.T) {
	handler := &contextProbeHandler{}
	pipeline := NewExtractPipeline(handler)

	result, err := pipeline.Run("main.go", []byte("package main\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if handler.seen != nil {
		t.Fatal("expected Run to keep parser context nil")
	}
	if strings.Contains(result.Nodes[0].ID, "[RepoPrefix:") || result.Nodes[0].RepoPrefix != "" {
		t.Fatalf("expected nil parser context to keep old file node identity, got %#v", result.Nodes[0])
	}
}

func TestRunSharesFuncRangeIndexWithHandlerContext(t *testing.T) {
	handler := &contextProbeHandler{}
	pipeline := NewExtractPipeline(handler)

	result, err := pipeline.Run("main.go", []byte("package main\nfunc probe() {}\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if handler.stageCtx == nil {
		t.Fatal("expected stage handler context")
	}
	if got := handler.stageCtx.GetFuncRangeIndex(); got == nil {
		t.Fatal("expected file function range index")
	} else {
		if got != result.FuncRangeIndex {
			t.Fatalf("stage index = %p, result index = %p", got, result.FuncRangeIndex)
		}
		if owner := got.FindEnclosingFunc(3); owner != "probe-function" {
			t.Fatalf("FindEnclosingFunc(3) = %q, want probe-function", owner)
		}
	}
}
