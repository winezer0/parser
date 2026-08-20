package basetypes

import (
	"strings"
	"testing"
)

// fileParserContextFixture builds a parser context for file-node tests.
func fileParserContextFixture() *ParserContext {
	return &ParserContext{
		Workspace: &WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-a",
			WorkspaceID: "ws-1",
			ProjectID:   "proj-1",
			ScopeID:     "scope-1",
		},
		Module: &ModuleContext{
			Root:       "/workspace/app",
			Language:   "go",
			ModuleName: "example/app",
		},
	}
}

func TestPrepareFileNodeAppliesParserContextAndID(t *testing.T) {
	node := PrepareFileNode(FileNodeSpec{
		Name:     "src/main.go",
		FilePath: "src/main.go",
		EndLine:  12,
		Language: LanguageGo,
		PkgName:  "app",
	}, fileParserContextFixture())

	if node.Kind != KindFile || node.StartLine != 1 || node.EndLine != 12 {
		t.Fatalf("file node fields mismatch: %#v", node)
	}
	if node.RepoPrefix != "repo-a" || node.WorkspaceID != "ws-1" || node.ProjectID != "proj-1" {
		t.Fatalf("parser context fields missing: %#v", node)
	}
	if node.Meta[MetaModuleName] != "example/app" {
		t.Fatalf("parser context meta missing: %#v", node.Meta)
	}
	if !strings.Contains(node.ID, "[ScopeID:scope-1]") || !strings.Contains(node.ID, "[PkgName:app]") {
		t.Fatalf("context-aware file ID mismatch: %s", node.ID)
	}
}

func TestPrepareFileNodeDefaultsStartLine(t *testing.T) {
	node := PrepareFileNode(FileNodeSpec{Name: "mapper.xml", FilePath: "mapper.xml", Language: "mybatis"}, nil)

	if node.StartLine != 1 {
		t.Fatalf("expected default start line 1, got %d", node.StartLine)
	}
	if node.ID == "" {
		t.Fatal("expected file node ID")
	}
}
