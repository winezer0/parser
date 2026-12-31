package mybatis

import (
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
			Root:        "/workspace",
			RepoPrefix:  "repo-mybatis",
			WorkspaceID: "ws-mybatis",
			ProjectID:   "proj-mybatis",
			ScopeID:     "scope-mybatis",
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
	if stmt.RepoPrefix != "repo-mybatis" || stmt.WorkspaceID != "ws-mybatis" || stmt.ProjectID != "proj-mybatis" || stmt.ScopeID != "scope-mybatis" {
		t.Fatalf("node scope = (%q, %q, %q, %q)", stmt.RepoPrefix, stmt.WorkspaceID, stmt.ProjectID, stmt.ScopeID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeDefines && edge.To == stmt.ID && edge.UnresolvedTarget == nil {
			return
		}
	}
	t.Fatal("missing defines edge to the stored MyBatis statement")
}

func findMyBatisNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}
