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
	seen *basetypes.ParserContext
}

func (h *contextProbeHandler) Language() string { return "go" }

func (h *contextProbeHandler) Extensions() []string { return []string{".go"} }

func (h *contextProbeHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }

func (h *contextProbeHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.seen = em.Context
}

func TestRunWithContextPassesParserContextToEmitter(t *testing.T) {
	handler := &contextProbeHandler{}
	pipeline := NewExtractPipeline(handler)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{Root: "/workspace", RepoPrefix: "repo-a", WorkspaceID: "ws-1", ProjectID: "proj-1"},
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
	if handler.seen != pc {
		t.Fatal("expected parser context to be passed through NodeEmitter")
	}
	fileNode := result.Nodes[0]
	if fileNode.RepoPrefix != "repo-a" || fileNode.WorkspaceID != "ws-1" || fileNode.ProjectID != "proj-1" {
		t.Fatalf("expected file node context fields, got %#v", fileNode)
	}
	if fileNode.Meta[basetypes.MetaModuleName] != "example/app" || fileNode.Meta[basetypes.MetaWorkspaceRoot] != "/workspace" {
		t.Fatalf("expected file node context meta, got %#v", fileNode.Meta)
	}
	if !strings.Contains(fileNode.ID, "[RepoPrefix:repo-a]") {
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
