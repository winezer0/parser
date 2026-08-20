package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

func TestMyBatisParserMatrix(t *testing.T) {
	src := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE mapper PUBLIC "-//mybatis.org//DTD Mapper 3.0//EN" "http://mybatis.org/dtd/mybatis-3-mapper.dtd">
<mapper namespace="com.acme.UserMapper">
    <sql id="columns">id, name, email</sql>
    <select id="findUser" resultType="com.acme.User" parameterType="long">
        SELECT <include refid="columns"/> FROM users
        <where><if test="name != null">AND name = #{name}</if> WHERE id = #{id}</where>
    </select>
    <insert id="createUser" parameterType="com.acme.User">
        INSERT INTO users(name) VALUES(#{name})
    </insert>
    <update id="renameUser" parameterType="com.acme.User">
        UPDATE users SET name = #{name} WHERE id = #{id}
    </update>
    <delete id="removeUser" parameterType="long">
        DELETE FROM users WHERE id = #{id}
    </delete>
</mapper>`)
	path := `mapper\UserMapper.xml`
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-mybatis",
			WorkspaceID: "ws-mybatis",
			ProjectID:   "proj-mybatis",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/java",
			Language:   "mybatis",
			ModuleName: "user-service",
		},
	}

	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	language, ok := registry.DetectLanguageContent(path, src)
	if !ok || language != "mybatis" {
		t.Fatalf("MyBatis content detection = (%q, %v)", language, ok)
	}
	extractor, ok := registry.GetByLanguage(language)
	if !ok {
		t.Fatalf("MyBatis extractor is not registered")
	}
	result, err := extractor.Extract(path, src, pc)
	if err != nil {
		t.Fatal(err)
	}

	wantPath := basetypes.NormalizePhysicalPath(path)
	fileNode := mybatisTestNode(result.Nodes, basetypes.KindFile, "UserMapper.xml")
	if fileNode == nil || fileNode.FilePath != wantPath {
		t.Fatalf("file node = %#v, want normalized path %q", fileNode, wantPath)
	}
	if fileNode.Meta == nil || fileNode.Meta[basetypes.MetaMybatisNamespace] != "com.acme.UserMapper" {
		t.Fatalf("file namespace metadata = %#v", fileNode.Meta)
	}
	if fileNode.RepoPrefix != "repo-mybatis" || fileNode.WorkspaceID != "ws-mybatis" || fileNode.ProjectID != "proj-mybatis" {
		t.Fatalf("file parser context = (%q, %q, %q)", fileNode.RepoPrefix, fileNode.WorkspaceID, fileNode.ProjectID)
	}

	wantStatements := map[string]string{
		"findUser":   "select",
		"createUser": "insert",
		"renameUser": "update",
		"removeUser": "delete",
	}
	statementNodes := make(map[string]*basetypes.Node, len(wantStatements))
	for name, sqlKind := range wantStatements {
		node := mybatisTestNode(result.Nodes, basetypes.KindMethod, name)
		if node == nil {
			t.Fatalf("missing MyBatis statement node %q", name)
		}
		statementNodes[name] = node
		if node.Meta == nil || node.Meta[basetypes.MetaMybatisSQLKind] != sqlKind || node.Meta[basetypes.MetaMybatisStatement] != name {
			t.Errorf("statement %q metadata = %#v", name, node.Meta)
		}
		if node.Meta[basetypes.MetaMybatisNamespace] != "com.acme.UserMapper" {
			t.Errorf("statement %q namespace = %#v", name, node.Meta[basetypes.MetaMybatisNamespace])
		}
		if sql := node.Meta[basetypes.MetaMybatisSQL].(string); !strings.Contains(strings.ToUpper(sql), strings.ToUpper(sqlKind)) {
			t.Errorf("statement %q SQL metadata = %q", name, sql)
		}
		if name == "findUser" {
			sql := node.Meta[basetypes.MetaMybatisSQL].(string)
			for _, fragment := range []string{"AND name = #{name}", "WHERE id = #{id}"} {
				if !strings.Contains(sql, fragment) {
					t.Errorf("statement %q SQL metadata missing dynamic fragment %q: %q", name, fragment, sql)
				}
			}
		}
		if node.FilePath != wantPath {
			t.Errorf("statement %q path = %q, want %q", name, node.FilePath, wantPath)
		}
	}

	fragment := mybatisTestNode(result.Nodes, basetypes.KindFunction, "columns")
	if fragment == nil || fragment.Meta == nil || fragment.Meta[basetypes.MetaMybatisFragment] != true {
		t.Fatalf("missing SQL fragment metadata: %#v", fragment)
	}

	assertEdgeSemanticContracts(t, result, wantPath)
	defines := 0
	calls := 0
	include := 0
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.SourceFile != wantPath {
			t.Errorf("edge source path = %q, want %q", edge.SourceFile, wantPath)
		}
		switch edge.Kind {
		case basetypes.EdgeDefines:
			if edge.From != fileNode.ID {
				t.Errorf("defines edge source = %q, want file %q", edge.From, fileNode.ID)
			}
			target := basetypes.ParseToNode(edge.To)
			if target.NodeKind != basetypes.KindFunction && target.NodeKind != basetypes.KindMethod {
				t.Errorf("defines target kind = %q, edge = %#v", target.NodeKind, edge)
			}
			defines++
		case basetypes.EdgeCalls:
			target := basetypes.ParseToNode(edge.To)
			if target.NodeKind != basetypes.KindFunction || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaMybatisMapper {
				t.Errorf("MyBatis call edge = %#v, target = %#v", edge, target)
			}
			if _, ok := statementNodes[target.Name]; !ok {
				t.Errorf("call target %q is not a statement", target.Name)
			}
			calls++
		case basetypes.EdgeReferences:
			if len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaMybatisInclude || edge.From != statementNodes["findUser"].ID {
				t.Errorf("MyBatis include edge = %#v", edge)
			}
			target := basetypes.ParseToNode(edge.To)
			if target.NodeKind != basetypes.KindFunction || target.Name != "columns" || edge.Meta[basetypes.MetaMybatisRefID] != "columns" {
				t.Errorf("include target/meta = %#v / %#v", target, edge.Meta)
			}
			include++
		}
	}
	if defines != len(wantStatements)+1 {
		t.Errorf("defines edges = %d, want %d", defines, len(wantStatements)+1)
	}
	if calls != len(wantStatements) {
		t.Errorf("calls edges = %d, want %d", calls, len(wantStatements))
	}
	if include != 1 {
		t.Errorf("include edges = %d, want 1", include)
	}
}

func TestMyBatisParserMatrix_NonMapperAndMalformedXML(t *testing.T) {
	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	cases := []struct {
		name      string
		path      string
		src       string
		wantLang  string
		wantNodes int
	}{
		{name: "non_mapper_xml", path: "config.xml", src: `<root><item>value</item></root>`, wantLang: "mybatis", wantNodes: 1},
		{name: "malformed_mapper", path: `mapper\Broken.xml`, src: `<mapper namespace="broken"><select id="find">`, wantLang: "mybatis", wantNodes: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok || language != tc.wantLang {
				t.Fatalf("language detection = (%q, %v), want %q", language, ok, tc.wantLang)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor is not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || len(result.Nodes) != tc.wantNodes {
				t.Fatalf("nodes = %d, want %d; result = %#v", len(result.Nodes), tc.wantNodes, result)
			}
		})
	}
}

func mybatisTestNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}
