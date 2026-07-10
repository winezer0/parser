package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJSStoreFactoryCallNames(t *testing.T) {
	expected := []string{"create", "createStore", "configureStore", "createSlice", "defineStore", "makeAutoObservable", "makeObservable", "observable"}
	for _, name := range expected {
		if !jsStoreFactoryCallNames[name] {
			t.Errorf("expected %q to be a store factory call name", name)
		}
	}
}

func TestJSIsStoreOptionKey(t *testing.T) {
	if !JSIsStoreOptionKey("actions") {
		t.Error("expected 'actions' to be a store option key")
	}
	if !JSIsStoreOptionKey("reducers") {
		t.Error("expected 'reducers' to be a store option key")
	}
	if JSIsStoreOptionKey("data") {
		t.Error("expected 'data' not to be a store option key")
	}
}

func TestJSParseGetStateChain(t *testing.T) {
	binding, ok := JSParseGetStateChain("useStore.getState()")
	if !ok || binding != "useStore" {
		t.Fatalf("expected useStore, got %q", binding)
	}

	_, ok = JSParseGetStateChain("foo.bar()")
	if ok {
		t.Fatal("expected false for non-getState chain")
	}
}

func TestComponentRefName_PascalCase(t *testing.T) {
	if got := ComponentRefName("MyButton"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_KebabCase(t *testing.T) {
	if got := ComponentRefName("my-button"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_MultiHyphen(t *testing.T) {
	if got := ComponentRefName("my-custom-button"); got != "MyCustomButton" {
		t.Fatalf("expected MyCustomButton, got %q", got)
	}
}

func TestComponentRefName_Empty(t *testing.T) {
	if got := ComponentRefName(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestIsComponentTagName_PascalCase(t *testing.T) {
	if !isComponentTagName("MyComponent") {
		t.Error("expected true for PascalCase")
	}
}

func TestIsComponentTagName_KebabCase(t *testing.T) {
	if !isComponentTagName("my-component") {
		t.Error("expected true for kebab-case")
	}
}

func TestIsComponentTagName_HTML(t *testing.T) {
	if isComponentTagName("div") {
		t.Error("expected false for HTML element")
	}
}

func TestIsComponentTagName_SvelteSpecial(t *testing.T) {
	if isComponentTagName("svelte:self") {
		t.Error("expected false for svelte: special element")
	}
}

func TestIsComponentTagName_AstroSpecial(t *testing.T) {
	if isComponentTagName("astro:image") {
		t.Error("expected false for astro: special element")
	}
}

func TestDetectJSRealtime_WebSocket(t *testing.T) {
	src := []byte(`function connect() {
    const ws = new WebSocket("wss://example.com/ws");
}`)
	events := DetectJSRealtimeEvents(src)
	if len(events) == 0 {
		t.Fatal("expected WebSocket event")
	}
	if events[0].Transport != TransportWebSocket {
		t.Fatalf("expected websocket transport, got %s", events[0].Transport)
	}
	if events[0].Topic != "wss://example.com/ws" {
		t.Fatalf("expected wss://example.com/ws, got %s", events[0].Topic)
	}
}

func TestDetectJSRealtime_EventSource(t *testing.T) {
	src := []byte(`const es = new EventSource("/api/events");`)
	events := DetectJSRealtimeEvents(src)
	if len(events) == 0 {
		t.Fatal("expected EventSource event")
	}
	if events[0].Transport != TransportSSE {
		t.Fatalf("expected sse transport, got %s", events[0].Transport)
	}
}

func TestDetectJSRealtime_NoMatch(t *testing.T) {
	src := []byte(`const x = 42;`)
	events := DetectJSRealtimeEvents(src)
	if len(events) != 0 {
		t.Fatal("expected no realtime events")
	}
}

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
	result, err := extractor.Extract("UserMapper.xml", src)
	if err != nil {
		t.Fatal(err)
	}

	var stmtCount int
	for _, n := range result.Nodes {
		if n.Kind == "method" && n.Meta != nil && n.Meta["mybatis_statement"] != nil {
			stmtCount++
			switch n.Name {
			case "findUser":
				if n.Meta["mybatis_sql_kind"] != "select" {
					t.Errorf("expected sql_kind select for findUser")
				}
			case "createUser":
				if n.Meta["mybatis_sql_kind"] != "insert" {
					t.Errorf("expected sql_kind insert for createUser")
				}
			}
		}
	}
	if stmtCount != 2 {
		t.Fatalf("expected 2 statement nodes, got %d", stmtCount)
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
	result, err := extractor.Extract("UserMapper.xml", src)
	if err != nil {
		t.Fatal(err)
	}

	var fragFound, refFound bool
	for _, n := range result.Nodes {
		if n.Kind == "function" && n.Name == "userColumns" {
			fragFound = true
		}
	}
	for _, e := range result.Edges {
		if e.Kind == "references" && e.Meta[basetypes.MetaVia] == "mybatis.include" {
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
	result, err := extractor.Extract("test.xml", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) != 1 {
		t.Fatalf("expected only file node, got %d nodes", len(result.Nodes))
	}
}
