package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractClassInheritanceUsesTypeEndpoint(t *testing.T) {
	src := []byte(`class Base {};

class Derived : public Base {};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.Name != "Base" {
			continue
		}
		if to.NodeKind != basetypes.KindType {
			t.Fatalf("expected Base extends endpoint kind type, got %s", to.NodeKind)
		}
		return
	}
	t.Fatal("expected Derived extends Base edge")
}

func TestExtractClassInheritanceUsesQualifiedBaseShortName(t *testing.T) {
	src := []byte(`namespace common { class Base {}; }
namespace app {
class Derived : public common::Base {};
}`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.NodeKind == basetypes.KindType && to.Name == "Base" {
			return
		}
	}
	t.Fatal("expected Derived extends qualified Base edge")
}

// TestExtractCppGraphAppliesParserContext verifies context consistency across C++ graph objects.
func TestExtractCppGraphAppliesParserContext(t *testing.T) {
	src := []byte(`class Base {};

template <typename T>
class Derived : public Base {
public:
    T value;
    T set_value(T next) { value = next; return next; }
};
`)
	pc := &basetypes.ParserContext{Workspace: &basetypes.WorkspaceContext{
		Root:        "C:/workspace",
		RepoPrefix:  "repo/example",
		WorkspaceID: "workspace-1",
		ProjectID:   "project-1",
	}}
	result, err := NewCppExtractor().Extract("src/example.cpp", src, pc)
	if err != nil {
		t.Fatal(err)
	}

	requiredNodes := map[string]basetypes.NodeKind{
		"Base":      basetypes.KindType,
		"Derived":   basetypes.KindType,
		"T":         basetypes.KindGenericParam,
		"value":     basetypes.KindField,
		"set_value": basetypes.KindMethod,
	}
	for name, kind := range requiredNodes {
		node := findCppNode(result, name, kind)
		if node == nil {
			t.Fatalf("expected %s node %q", kind, name)
		}
		assertCppContext(t, node.RepoPrefix, node.WorkspaceID, node.ProjectID)
	}

	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Meta[basetypes.MetaRepoPrefix] != "repo/example" ||
			edge.Meta[basetypes.MetaWorkspaceID] != "workspace-1" ||
			edge.Meta[basetypes.MetaProjectID] != "project-1" {
			t.Fatalf("edge %s lacks parser context metadata: %#v", edge.Kind, edge.Meta)
		}
		to := basetypes.ParseToNode(edge.To)
		if to.RepoPrefix != "repo/example" || to.WorkspaceID != "workspace-1" || to.ProjectID != "project-1" {
			t.Fatalf("edge %s target lacks parser context: %#v", edge.Kind, to)
		}
	}
}

// findCppNode finds a node by its semantic kind and name.
func findCppNode(result *basetypes.ExtractionResult, name string, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range result.Nodes {
		if node != nil && node.Name == name && node.Kind == kind {
			return node
		}
	}
	return nil
}

// assertCppContext checks the workspace isolation fields copied to a node.
func assertCppContext(t *testing.T, repoPrefix, workspaceID, projectID string) {
	t.Helper()
	if repoPrefix != "repo/example" || workspaceID != "workspace-1" || projectID != "project-1" {
		t.Fatalf("unexpected parser context: repo=%q workspace=%q project=%q", repoPrefix, workspaceID, projectID)
	}
}
