package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func jsSyntheticParserContext() *basetypes.ParserContext {
	return &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-js",
			WorkspaceID: "ws-js",
			ProjectID:   "proj-js",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/web",
			Language:   basetypes.LanguageJavaScript,
			ModuleName: "web",
		},
	}
}

func TestJavaScriptRouteSyntheticIDUsesParserContext(t *testing.T) {
	src := []byte(`const app = express();

function handler() {}

app.get("/users/:id", handler);
`)
	result, err := NewJavaScriptExtractor().Extract("web/app.js", src, jsSyntheticParserContext())
	if err != nil {
		t.Fatal(err)
	}
	route := findJSSyntheticNode(result.Nodes, basetypes.KindEvent, "/users/{p1}")
	if route == nil {
		t.Fatal("missing express route event node")
	}
	assertJSSyntheticScopedID(t, route.ID)
	if route.RepoPrefix != "repo-js" || route.WorkspaceID != "ws-js" || route.ProjectID != "proj-js" {
		t.Fatalf("node scope = (%q, %q, %q)", route.RepoPrefix, route.WorkspaceID, route.ProjectID)
	}
	edge := findJSSyntheticEdgeTo(result.Edges, basetypes.EdgeDefines, route.ID)
	if edge == nil {
		t.Fatalf("missing defines edge to %q", route.ID)
	}
	assertJSSyntheticScopedID(t, edge.To)
}

func findJSSyntheticNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func findJSSyntheticEdgeTo(edges []*basetypes.Edge, kind basetypes.EdgeKind, to string) *basetypes.Edge {
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.To == to {
			return edge
		}
	}
	return nil
}

func assertJSSyntheticScopedID(t *testing.T, id string) {
	t.Helper()
	for _, marker := range []string{
		"[RepoPrefix:repo-js]",
		"[WorkspaceID:ws-js]",
		"[ProjectID:proj-js]",
	} {
		if !strings.Contains(id, marker) {
			t.Fatalf("ID %q missing marker %s", id, marker)
		}
	}
}
