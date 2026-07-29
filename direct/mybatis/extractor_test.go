package mybatis

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestIsMyBatisMapper_Doctype(t *testing.T) {
	src := []byte(`<!DOCTYPE mapper PUBLIC "-//mybatis.org//DTD Mapper 3.0//EN" "http://mybatis.org/dtd/mybatis-3-mapper.dtd">
<mapper namespace="com.app.UserMapper">
    <select id="findUser">SELECT * FROM users WHERE id = #{id}</select>
</mapper>`)
	if !IsMyBatisMapper(src) {
		t.Error("expected true for MyBatis mapper with DOCTYPE")
	}
}

func TestIsMyBatisMapper_NamespaceAttr(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <select id="findUser">SELECT * FROM users</select>
</mapper>`)
	if !IsMyBatisMapper(src) {
		t.Error("expected true for MyBatis mapper with namespace")
	}
}

func TestIsMyBatisMapper_NonMapper(t *testing.T) {
	src := []byte(`<root><child>text</child></root>`)
	if IsMyBatisMapper(src) {
		t.Error("expected false for non-mapper XML")
	}
}

func TestMyBatisExtract_Basic(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <select id="findUser">SELECT * FROM users WHERE id = #{id}</select>
    <insert id="createUser">INSERT INTO users (name) VALUES (#{name})</insert>
</mapper>`)
	extractor := NewMyBatisExtractor()
	result, err := extractor.Extract("UserMapper.xml", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var stmtCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Meta != nil && n.Meta[basetypes.MetaMybatisStatement] != nil {
			stmtCount++
			switch n.Name {
			case "findUser":
				if n.Meta[basetypes.MetaMybatisSQLKind] != "select" {
					t.Errorf("expected sql_kind select for findUser")
				}
			case "createUser":
				if n.Meta[basetypes.MetaMybatisSQLKind] != "insert" {
					t.Errorf("expected sql_kind insert for createUser")
				}
			}
		}
	}
	if stmtCount != 2 {
		t.Fatalf("expected 2 statement nodes, got %d", stmtCount)
	}
}

func TestMyBatisExtractWithParserContext(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <select id="findUser">SELECT * FROM users WHERE id = #{id}</select>
</mapper>`)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{RepoPrefix: "repo-a", WorkspaceID: "ws-1", ProjectID: "proj-1"},
		Module:    &basetypes.ModuleContext{ModuleName: "mybatis-app", Language: "mybatis"},
	}

	result, err := NewMyBatisExtractor().Extract("UserMapper.xml", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if result.Nodes[0].RepoPrefix != "repo-a" || result.Nodes[0].Meta[basetypes.MetaModuleName] != "mybatis-app" {
		t.Fatalf("expected mybatis file node context, got %#v", result.Nodes[0])
	}
}

func TestMyBatisExtract_IncludeFragment(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <sql id="userColumns">id, name, email</sql>
    <select id="findUser">
        SELECT <include refid="userColumns" /> FROM users WHERE id = #{id}
    </select>
</mapper>`)
	extractor := NewMyBatisExtractor()
	result, err := extractor.Extract("UserMapper.xml", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fragFound, refFound bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "userColumns" {
			fragFound = true
		}
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReferences && e.Via == basetypes.ViaMybatisInclude {
			refFound = true
		}
	}
	if !fragFound {
		t.Error("expected fragment node for userColumns")
	}
	if !refFound {
		t.Error("expected include reference edge")
	}
}

func TestMyBatisExtract_NonMapper(t *testing.T) {
	src := []byte(`<root><item>test</item></root>`)
	extractor := NewMyBatisExtractor()
	result, err := extractor.Extract("test.xml", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) != 1 {
		t.Fatalf("expected only file node, got %d nodes", len(result.Nodes))
	}
}
