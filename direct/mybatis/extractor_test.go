package mybatis

import (
	"strings"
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
	if len(result.Nodes) == 0 || result.Nodes[0].StartLine != 1 || result.Nodes[0].EndLine != 4 {
		t.Fatalf("file node location = %d-%d, want 1-4", result.Nodes[0].StartLine, result.Nodes[0].EndLine)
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
	if result.FileFactIndex == nil {
		t.Fatal("expected MyBatis extraction to publish FileFactIndex")
	}
	if len(result.FileFactIndex.Functions()) != 2 {
		t.Fatalf("expected file fact index to include both statements, got %d", len(result.FileFactIndex.Functions()))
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
		if e.Kind == basetypes.EdgeReferences && len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaMybatisInclude {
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

func TestMyBatisExtract_DynamicDialectAndResultMapMetadata(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper" databaseId="postgres">
    <resultMap id="userMap" type="com.app.User"/>
    <select id="search" resultMap="userMap" databaseId="postgres">
        SELECT <include refid="columns"/> FROM users
        <where><if test="name != null">AND name = #{name,jdbcType=VARCHAR}</if>
        <foreach collection="ids" item="id" open="AND id IN (" separator="," close=")">#{id}</foreach></where>
        <bind name="pattern" value="'%' + name + '%'"/>
    </select>
</mapper>`)
	result, err := NewMyBatisExtractor().Extract("UserMapper.xml", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var statement, resultMap *basetypes.Node
	for _, node := range result.Nodes {
		if node.Name == "search" && node.Kind == basetypes.KindMethod {
			statement = node
		}
		if node.Name == "userMap" && node.Kind == basetypes.KindResource {
			resultMap = node
		}
	}
	if statement == nil || resultMap == nil {
		t.Fatalf("missing statement/resultMap nodes: statement=%v resultMap=%v", statement != nil, resultMap != nil)
	}
	if statement.Meta[basetypes.MetaDialect] != "postgres" || statement.Meta[basetypes.MetaMybatisDatabaseID] != "postgres" {
		t.Fatalf("statement dialect metadata = %#v", statement.Meta)
	}
	tags, _ := statement.Meta[basetypes.MetaMybatisDynamicTags].([]string)
	for _, want := range []string{"if", "foreach", "where", "bind", "include"} {
		if !containsString(tags, want) {
			t.Errorf("dynamic tags = %v, missing %q", tags, want)
		}
	}
	params, _ := statement.Meta[basetypes.MetaMybatisParameterRefs].([]string)
	for _, want := range []string{"name", "id"} {
		if !containsString(params, want) {
			t.Errorf("parameter refs = %v, missing %q", params, want)
		}
	}
	binds, _ := statement.Meta[basetypes.MetaMybatisBindVars].([]string)
	if !containsString(binds, "pattern") {
		t.Errorf("bind vars = %v, missing pattern", binds)
	}
	var resultMapRef bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReferences && edge.From == statement.ID && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaMybatisMapper {
			target := basetypes.ToNodeFromID(edge.To)
			if target.NodeKind == basetypes.KindResource && target.Name == "userMap" {
				resultMapRef = true
			}
		}
	}
	if !resultMapRef {
		t.Fatal("missing statement to resultMap reference edge")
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
		if edge.Kind == basetypes.EdgeReferences && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaMybatisInclude {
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

func TestMyBatisExtract_DynamicSQLPreservesExecutableFragments(t *testing.T) {
	src := []byte(`<mapper namespace="com.app.UserMapper">
    <select id="searchUsers" parameterType="map">
        SELECT id, name FROM users
        <where>
            <if test="name != null">AND name = #{name}</if>
            <if test="ids != null">
                AND id IN
                <foreach collection="ids" item="id" open="(" separator="," close=")">#{id}</foreach>
            </if>
        </where>
    </select>
</mapper>`)
	result, err := NewMyBatisExtractor().Extract("mapper/UserMapper.xml", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	stmt := findMyBatisNode(result.Nodes, basetypes.KindMethod, "searchUsers")
	if stmt == nil || stmt.Meta == nil {
		t.Fatal("missing dynamic SQL statement node")
	}
	sql, _ := stmt.Meta[basetypes.MetaMybatisSQL].(string)
	for _, fragment := range []string{"SELECT id, name FROM users", "AND name = #{name}", "AND id IN", "#{id}"} {
		if !strings.Contains(sql, fragment) {
			t.Errorf("dynamic SQL missing %q: %q", fragment, sql)
		}
	}
	if stmt.Meta[basetypes.MetaMybatisParameterType] != "map" {
		t.Errorf("parameter_type = %#v, want map", stmt.Meta[basetypes.MetaMybatisParameterType])
	}
}
