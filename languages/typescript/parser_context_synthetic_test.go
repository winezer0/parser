package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func tsSyntheticParserContext() *basetypes.ParserContext {
	return &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-ts",
			WorkspaceID: "ws-ts",
			ProjectID:   "proj-ts",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/web",
			Language:   basetypes.LanguageTypeScript,
			ModuleName: "@acme/web",
		},
	}
}

func TestTypeScriptSyntheticIDsUseParserContext(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		nodeKind basetypes.NodeKind
		nodeName string
		edgeKind basetypes.EdgeKind
	}{
		{
			name: "express route",
			src: `const app = express();

function handler() {}

app.get("/users/:id", handler);
`,
			nodeKind: basetypes.KindEvent,
			nodeName: "/users/{p1}",
		},
		{
			name: "pubsub topic",
			src: `function publishOrder(kafka: any) {
	kafka.publish("orders.created", {});
}
`,
			nodeKind: basetypes.KindEvent,
			nodeName: "orders.created",
			edgeKind: basetypes.EdgeEmits,
		},
		{
			name: "env config",
			src: `function readConfig() {
	return process.env.API_KEY;
}
`,
			nodeKind: basetypes.KindConfigKey,
			nodeName: "API_KEY",
			edgeKind: basetypes.EdgeReadsConfig,
		},
	}

	extractor := NewTypeScriptExtractor()
	pc := tsSyntheticParserContext()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extractor.Extract("web/app.ts", []byte(tt.src), pc)
			if err != nil {
				t.Fatal(err)
			}
			node := findTSSyntheticNode(result.Nodes, tt.nodeKind, tt.nodeName)
			if node == nil {
				t.Fatalf("missing %s node %q", tt.nodeKind, tt.nodeName)
			}
			assertTSSyntheticScopedID(t, node.ID)
			if node.RepoPrefix != "repo-ts" || node.WorkspaceID != "ws-ts" || node.ProjectID != "proj-ts" {
				t.Fatalf("node scope = (%q, %q, %q)", node.RepoPrefix, node.WorkspaceID, node.ProjectID)
			}
			if tt.edgeKind == "" {
				return
			}
			edge := findTSSyntheticEdgeTo(result.Edges, tt.edgeKind, node.ID)
			if edge == nil {
				t.Fatalf("missing %s edge to %q", tt.edgeKind, node.ID)
			}
			assertTSSyntheticScopedID(t, edge.To)
		})
	}
}

func findTSSyntheticNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func findTSSyntheticEdgeTo(edges []*basetypes.Edge, kind basetypes.EdgeKind, to string) *basetypes.Edge {
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.To == to {
			return edge
		}
	}
	return nil
}

func assertTSSyntheticScopedID(t *testing.T, id string) {
	t.Helper()
	if strings.HasPrefix(id, "UNRS::") {
		t.Fatalf("synthetic ID must be resolved, got %q", id)
	}
	for _, marker := range []string{
		"[RepoPrefix:repo-ts]",
		"[WorkspaceID:ws-ts]",
		"[ProjectID:proj-ts]",
	} {
		if !strings.Contains(id, marker) {
			t.Fatalf("ID %q missing marker %s", id, marker)
		}
	}
}
