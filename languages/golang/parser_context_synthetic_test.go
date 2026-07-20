package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func goSyntheticParserContext() *basetypes.ParserContext {
	return &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-synthetic",
			WorkspaceID: "ws-synthetic",
			ProjectID:   "proj-synthetic",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/service",
			Language:   basetypes.LanguageGo,
			ModuleName: "example.com/service",
		},
	}
}

func TestGoSyntheticIDsUseParserContext(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		nodeKind basetypes.NodeKind
		nodeName string
		edgeKind basetypes.EdgeKind
	}{
		{
			name: "config key",
			src: `package foo

import "github.com/spf13/viper"

func GetPort() int {
	return viper.GetInt("server.port")
}
`,
			nodeKind: basetypes.KindConfigKey,
			nodeName: "server.port",
			edgeKind: basetypes.EdgeReadsConfig,
		},
		{
			name: "feature flag",
			src: `package foo

import "gopkg.in/launchdarkly/go-server-sdk.v5/lduser"

func Handler(ld *lduser.LDClient) bool {
	return ld.BoolVariation("new-dashboard", lduser.NewUserBuilder("user-1").Build(), false)
}
`,
			nodeKind: basetypes.KindFlag,
			nodeName: "new-dashboard",
			edgeKind: basetypes.EdgeTogglesFlag,
		},
		{
			name: "log event",
			src: `package foo

import "log/slog"

func Handler() {
	slog.Info("user.signup")
}
`,
			nodeKind: basetypes.KindEvent,
			nodeName: "user.signup",
			edgeKind: basetypes.EdgeEmits,
		},
		{
			name: "metric string",
			src: `package foo

func TrackMetric(client interface{}) {
	client.Increment("page.views")
}
`,
			nodeKind: basetypes.KindString,
			nodeName: "page.views",
			edgeKind: basetypes.EdgeEmits,
		},
		{
			name: "gorm table",
			src: `package foo

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name string
}
`,
			nodeKind: basetypes.KindTable,
			nodeName: "users",
			edgeKind: basetypes.EdgeModelsTable,
		},
	}

	extractor := NewGoExtractor()
	pc := goSyntheticParserContext()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extractor.Extract("service/foo.go", []byte(tt.src), pc)
			if err != nil {
				t.Fatal(err)
			}
			node := findGoSyntheticNode(result.Nodes, tt.nodeKind, tt.nodeName)
			if node == nil {
				t.Fatalf("missing %s node %q", tt.nodeKind, tt.nodeName)
			}
			assertGoSyntheticScopedID(t, node.ID)
			if node.RepoPrefix != "repo-synthetic" || node.WorkspaceID != "ws-synthetic" || node.ProjectID != "proj-synthetic" {
				t.Fatalf("node scope = (%q, %q, %q)", node.RepoPrefix, node.WorkspaceID, node.ProjectID)
			}
			edge := findGoSyntheticEdgeTo(result.Edges, tt.edgeKind, node.ID)
			if edge == nil {
				t.Fatalf("missing %s edge to %q", tt.edgeKind, node.ID)
			}
			assertGoSyntheticScopedID(t, edge.To)
		})
	}
}

func findGoSyntheticNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func findGoSyntheticEdgeTo(edges []*basetypes.Edge, kind basetypes.EdgeKind, to string) *basetypes.Edge {
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.To == to {
			return edge
		}
	}
	return nil
}

func assertGoSyntheticScopedID(t *testing.T, id string) {
	t.Helper()
	if strings.HasPrefix(id, "UNRS::") {
		t.Fatalf("synthetic ID must be resolved, got %q", id)
	}
	for _, marker := range []string{
		"[RepoPrefix:repo-synthetic]",
		"[WorkspaceID:ws-synthetic]",
		"[ProjectID:proj-synthetic]",
	} {
		if !strings.Contains(id, marker) {
			t.Fatalf("ID %q missing marker %s", id, marker)
		}
	}
}
