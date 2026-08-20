package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

func TestMyBatisAdvancedDynamicDialectMatrix(t *testing.T) {
	src := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<mapper namespace="com.acme.OrderMapper" databaseId="postgres">
    <resultMap id="orderMap" type="com.acme.Order"/>
    <sql id="orderColumns">
        <trim prefix="SELECT" suffixOverrides=",">
            id, status,
            <if test="includeTotal">total,</if>
        </trim>
    </sql>
    <select id="search" resultMap="orderMap" parameterType="map" databaseId="postgres">
        <include refid="orderColumns"/>
        <where>
            <choose>
                <when test="status != null">AND status = #{status}</when>
                <otherwise>AND archived = false</otherwise>
            </choose>
            <foreach collection="ids" item="id" open="AND id IN (" separator="," close=")">#{id}</foreach>
        </where>
    </select>
    <update id="rename" parameterType="map">
        UPDATE orders
        <set><if test="name != null">name = #{name},</if></set>
        WHERE id = #{id}
    </update>
</mapper>`)

	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	extractor, ok := registry.GetByLanguage("mybatis")
	if !ok {
		t.Fatal("MyBatis extractor is not registered")
	}
	result, err := extractor.Extract(`mapper\OrderMapper.xml`, src, nil)
	if err != nil {
		t.Fatal(err)
	}

	search := mybatisTestNode(result.Nodes, basetypes.KindMethod, "search")
	if search == nil {
		t.Fatal("missing search statement")
	}
	if search.Meta[basetypes.MetaDialect] != "postgres" || search.Meta[basetypes.MetaMybatisDatabaseID] != "postgres" {
		t.Fatalf("search dialect metadata = %#v", search.Meta)
	}
	if search.Meta[basetypes.MetaMybatisResultMap] != "orderMap" {
		t.Fatalf("search resultMap metadata = %#v", search.Meta)
	}
	for _, tag := range []string{"include", "where", "choose", "when", "otherwise", "foreach"} {
		if !mybatisMetaStringSliceContains(search.Meta[basetypes.MetaMybatisDynamicTags], tag) {
			t.Errorf("search dynamic tags = %#v, missing %q", search.Meta[basetypes.MetaMybatisDynamicTags], tag)
		}
	}
	for _, param := range []string{"status", "ids", "id"} {
		if !mybatisMetaStringSliceContains(search.Meta[basetypes.MetaMybatisParameterRefs], param) {
			t.Errorf("search parameter refs = %#v, missing %q", search.Meta[basetypes.MetaMybatisParameterRefs], param)
		}
	}
	sql, _ := search.Meta[basetypes.MetaMybatisSQL].(string)
	for _, fragment := range []string{"status = #{status}", "archived = false", "#{id}"} {
		if !strings.Contains(sql, fragment) {
			t.Errorf("search SQL missing %q: %q", fragment, sql)
		}
	}
	fragment := mybatisTestNode(result.Nodes, basetypes.KindFunction, "orderColumns")
	if fragment == nil {
		t.Fatal("missing orderColumns fragment")
	}
	for _, tag := range []string{"trim", "if"} {
		if !mybatisMetaStringSliceContains(fragment.Meta[basetypes.MetaMybatisDynamicTags], tag) {
			t.Fatalf("fragment dynamic tags = %#v, missing %q", fragment.Meta[basetypes.MetaMybatisDynamicTags], tag)
		}
	}

	rename := mybatisTestNode(result.Nodes, basetypes.KindMethod, "rename")
	if rename == nil || rename.Meta[basetypes.MetaMybatisSQLKind] != "update" {
		t.Fatalf("rename statement = %#v", rename)
	}
	if !mybatisMetaStringSliceContains(rename.Meta[basetypes.MetaMybatisDynamicTags], "set") {
		t.Fatalf("rename dynamic tags = %#v", rename.Meta[basetypes.MetaMybatisDynamicTags])
	}
	if !hasMyBatisIncludeEdge(result.Edges, search.ID, "orderColumns") {
		t.Fatal("missing include edge for orderColumns")
	}
}

func mybatisMetaStringSliceContains(value any, want string) bool {
	values, ok := value.([]string)
	if !ok {
		return false
	}
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func hasMyBatisIncludeEdge(edges []*basetypes.Edge, from, name string) bool {
	for _, edge := range edges {
		if edge == nil || edge.Kind != basetypes.EdgeReferences || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaMybatisInclude || edge.From != from {
			continue
		}
		if target := basetypes.ParseToNode(edge.To); target.Name == name {
			return true
		}
	}
	return false
}
