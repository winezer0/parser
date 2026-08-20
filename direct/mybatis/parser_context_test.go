package mybatis

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestMyBatisExtractorUsesParserContextForNodeAndEdgeIDs(t *testing.T) {
	src := []byte(`<mapper namespace="com.acme.UserMapper">
  <select id="selectUser" resultType="User">
    select * from users where id = #{id}
  </select>
</mapper>`)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:         "/workspace",
			RepoPrefix:   "repo-mybatis",
			WorkspaceID:  "ws-mybatis",
			RepositoryID: "repository-mybatis",
			ProjectID:    "proj-mybatis",
			ScopeID:      "scope-mybatis",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/java",
			Language:   "mybatis",
			ModuleName: "user-service",
		},
	}

	result, err := NewMyBatisExtractor().Extract("mapper/UserMapper.xml", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	stmt := findMyBatisNode(result.Nodes, basetypes.KindMethod, "selectUser")
	if stmt == nil {
		t.Fatal("missing MyBatis statement node")
	}
	assertMyBatisScopedID(t, stmt.ID)
	if stmt.RepoPrefix != "repo-mybatis" || stmt.WorkspaceID != "ws-mybatis" || stmt.ProjectID != "proj-mybatis" {
		t.Fatalf("node scope = (%q, %q, %q)", stmt.RepoPrefix, stmt.WorkspaceID, stmt.ProjectID)
	}
	edge := findMyBatisStatementDefineEdge(result.Edges, "selectUser")
	if edge == nil {
		t.Fatal("missing defines edge to MyBatis statement")
	}
	assertMyBatisScopedID(t, edge.To)
}

func findMyBatisNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func findMyBatisStatementDefineEdge(edges []*basetypes.Edge, name string) *basetypes.Edge {
	for _, edge := range edges {
		if edge == nil || edge.Kind != basetypes.EdgeDefines {
			continue
		}
		toNode := basetypes.ParseToNode(edge.To)
		if toNode.NodeKind == basetypes.KindMethod && toNode.Name == name && toNode.Language == "mybatis" {
			return edge
		}
	}
	return nil
}

func assertMyBatisScopedID(t *testing.T, id string) {
	t.Helper()
	if !strings.Contains(id, "[ScopeID:scope-mybatis]") {
		t.Fatalf("ID %q missing ScopeID marker", id)
	}
}
