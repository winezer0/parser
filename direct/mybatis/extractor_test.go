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

func TestMyBatisExtract_StatementMatrix(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <sql id="columns">id, name</sql>
    <select id="find" resultType="com.app.User" parameterType="long">
        SELECT <include refid="columns"/> FROM users WHERE id = #{id}
    </select>
    <insert id="create" parameterType="com.app.User">INSERT INTO users(name) VALUES(#{name})</insert>
    <update id="rename" parameterType="com.app.User">UPDATE users SET name=#{name}</update>
    <delete id="remove" parameterType="long">DELETE FROM users WHERE id=#{id}</delete>
</mapper>`)
	result, err := NewMyBatisExtractor().Extract(`mapper\UserMapper.xml`, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantKinds := map[string]string{"find": "select", "create": "insert", "rename": "update", "remove": "delete"}
	found := make(map[string]bool)
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod || node.Meta == nil {
			continue
		}
		kind, ok := node.Meta[basetypes.MetaMybatisSQLKind].(string)
		if !ok {
			continue
		}
		if wantKinds[node.Name] != kind {
			t.Errorf("statement %q kind = %q, want %q", node.Name, kind, wantKinds[node.Name])
		}
		if node.FilePath != "mapper/UserMapper.xml" {
			t.Errorf("statement %q path = %q, want normalized path", node.Name, node.FilePath)
		}
		found[node.Name] = true
	}
	for name := range wantKinds {
		if !found[name] {
			t.Errorf("missing statement %q", name)
		}
	}
	var includeFound bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReferences && edge.Via == basetypes.ViaMybatisInclude {
			includeFound = true
			break
		}
	}
	if !includeFound {
		t.Fatal("missing include reference edge in statement matrix")
	}
}

func TestMyBatisExtract_MalformedXMLDoesNotPanic(t *testing.T) {
	result, err := NewMyBatisExtractor().Extract("broken.xml", []byte(`<mapper namespace="broken"><select id="x">`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || len(result.Nodes) == 0 {
		t.Fatal("expected file result for malformed XML input")
	}
}
