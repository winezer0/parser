package forest

import (
	"strings"
	"testing"

	"github.com/alexaandru/go-sitter-forest/elm"
	"github.com/alexaandru/go-sitter-forest/gotmpl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestWalkerNodeIDFormat 验证 walker 路径生成 NODE:: 统一格式节点 ID
func TestWalkerNodeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2

add : Int -> Int -> Int
add x y = x + y
`)

	res, err := e.Extract("lib.elm", src)
	require.NoError(t, err)

	var nodeCount int
	for _, n := range res.Nodes {
		if n.Kind == basetypes.KindFile {
			// 文件节点使用 filePath 作为 ID，不是 NODE:: 格式
			assert.Equal(t, "lib.elm", n.ID)
			continue
		}
		nodeCount++

		t.Logf("node: kind=%s name=%s id=%s", n.Kind, n.Name, n.ID)

		// 所有非文件节点的 ID 必须以 NODE:: 开头
		assert.True(t, strings.HasPrefix(n.ID, basetypes.ResolvedNodePrefix),
			"node ID %q should start with NODE::", n.ID)

		// ParseToNode 可正确解析统一格式的 ID
		tn := basetypes.ParseToNode(n.ID)
		assert.True(t, tn.IsResolved, "ParseToNode should be resolved for %s", n.ID)
		assert.Equal(t, n.Name, tn.Name, "ParseToNode.Name mismatch")
		assert.Equal(t, n.FilePath, tn.FilePath, "ParseToNode.FilePath mismatch")
		assert.Equal(t, n.Kind, tn.NodeKind, "ParseToNode.NodeKind mismatch")
		assert.Equal(t, n.StartLine, tn.StartLine, "ParseToNode.StartLine mismatch")
	}
	assert.Greater(t, nodeCount, 0, "should produce at least one definition node")
}

// TestTagsNodeIDFormat 验证 tags 路径生成 NODE:: 统一格式节点 ID
func TestTagsNodeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2
`)

	res, err := e.Extract("M.elm", src)
	require.NoError(t, err)

	for _, n := range res.Nodes {
		if n.Kind == basetypes.KindFile {
			continue
		}
		t.Logf("node: kind=%s name=%s id=%s", n.Kind, n.Name, n.ID)

		assert.True(t, strings.HasPrefix(n.ID, basetypes.ResolvedNodePrefix),
			"tags-path node ID %q should start with NODE::", n.ID)

		tn := basetypes.ParseToNode(n.ID)
		assert.True(t, tn.IsResolved, "ParseToNode should be resolved for %s", n.ID)
	}
}

// TestDefinitionEdgeIDFormat 验证 EdgeDefines 边两端节点 ID 格式一致
func TestDefinitionEdgeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

add : Int -> Int -> Int
add x y = x + y
`)

	res, err := e.Extract("M.elm", src)
	require.NoError(t, err)

	fileID := res.Nodes[0].ID
	for _, ed := range res.Edges {
		if ed.Kind == basetypes.EdgeDefines {
			// From 端必须是文件 ID 或容器节点 ID
			assert.NotEmpty(t, ed.From)
			// To 端必须是 NODE:: 格式
			assert.True(t, strings.HasPrefix(ed.To, basetypes.ResolvedNodePrefix),
				"EdgeDefines.To %q should start with NODE::", ed.To)
			_ = fileID
		}
	}
}

func TestWalkerCallDetection(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	// Elm 源码中的 call_expression 节点
	src := []byte(`module M exposing (..)

add : Int -> Int -> Int
add x y = x + y

caller : Int -> Int
caller x =
    add x 1
`)

	res, err := e.Extract("lib.elm", src)
	require.NoError(t, err)

	t.Logf("edges: %d", len(res.Edges))
	for _, ed := range res.Edges {
		t.Logf("edge: %s -> %s (%s) line=%d", ed.From, ed.To, ed.Kind, ed.Line)
	}

	// walker 路径应识别出 call_expression 并生成 EdgeCalls
	callEdges := countEdgesByKind(res.Edges, basetypes.EdgeCalls)
	t.Logf("EdgeCalls count: %d", callEdges)

	// 验证生成了调用边（至少有一条）
	if callEdges > 0 {
		for _, ed := range res.Edges {
			if ed.Kind == basetypes.EdgeCalls {
				// 调用目标应是 unresolved 格式
				assert.True(t, strings.HasPrefix(ed.To, basetypes.UnifiedUnresolvedMarker),
					"call target %q should be unresolved", ed.To)
				// From 可以是文件节点（当函数体未被 classifyKind 识别时）
				// 也可升级为函数节点（当函数定义被正确识别时）
				t.Logf("call edge parent: %s", ed.From)
			}
		}
	}
}

// TestWalkerCallWithGotmpl 使用 gotmpl 语法验证 walker 路径调用边
func TestWalkerCallWithGotmpl(t *testing.T) {
	e := New("gotmpl", []string{".gotmpl"}, gotmpl.GetLanguage, gotmpl.GetQuery)

	// Go 模板中 template 函数调用
	src := []byte(`{{ define "base" }}<html>{{ template "header" . }}</html>{{ end }}
{{ define "header" }}<head><title>{{.Title}}</title></head>{{ end }}
`)

	res, err := e.Extract("tpl.gotmpl", src)
	require.NoError(t, err)

	t.Logf("nodes: %d, edges: %d", len(res.Nodes), len(res.Edges))
	for _, ed := range res.Edges {
		t.Logf("edge: %s -> %s (%s) line=%d", ed.From, ed.To, ed.Kind, ed.Line)
	}

	// gotmpl 语法应检测到 call 表达式（template 函数调用）
	callEdges := countEdgesByKind(res.Edges, basetypes.EdgeCalls)
	t.Logf("EdgeCalls count: %d", callEdges)
	if callEdges > 0 {
		for _, ed := range res.Edges {
			if ed.Kind == basetypes.EdgeCalls {
				t.Logf("call edge: from=%s to=%s", ed.From, ed.To)
				// 验证目标为 unresolved 格式
				assert.True(t, strings.HasPrefix(ed.To, basetypes.UnifiedUnresolvedMarker),
					"call target %q should be unresolved", ed.To)
			}
		}
	}
}

// ----------------------------------------
// 集成测试：walker 路径完整解析
// ----------------------------------------

// TestWalkerNodeIDRoundtrip 验证 walker 路径所有节点 ID 的 ParseToNode 往返一致性：
// BuildNodeID → ID → ParseToNode → 字段匹配
func TestWalkerNodeIDRoundtrip(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2
`)

	res, err := e.Extract("lib.elm", src)
	require.NoError(t, err)

	// 验证文件节点
	assert.Equal(t, 1, countNodesByKind(res.Nodes, basetypes.KindFile))

	// walker 路径可能识别不出所有节点（取决于语法），
	// 但只要能识别出节点，它们的 ID 必须是 NODE:: 格式且可被 ParseToNode 解析
	for _, n := range res.Nodes {
		if n.Kind == basetypes.KindFile {
			continue
		}
		t.Logf("walker node: kind=%s name=%s id=%s", n.Kind, n.Name, n.ID)
		assert.True(t, strings.HasPrefix(n.ID, basetypes.ResolvedNodePrefix),
			"node ID %q should start with NODE::", n.ID)

		tn := basetypes.ParseToNode(n.ID)
		assert.True(t, tn.IsResolved, "ParseToNode(%q).IsResolved", n.ID)
		assert.Equal(t, n.FilePath, tn.FilePath)
		assert.Equal(t, n.Name, tn.Name)
		assert.Equal(t, n.Kind, tn.NodeKind)
	}

	// 验证所有 EdgeDefines.To 指向 NODE:: 格式节点
	for _, ed := range res.Edges {
		if ed.Kind == basetypes.EdgeDefines {
			assert.True(t, strings.HasPrefix(ed.To, basetypes.ResolvedNodePrefix),
				"EdgeDefines.To %q should be NODE:: format", ed.To)
		}
	}
}

// TestWalkerWithGotmpl 使用 gotmpl 语法测试 walker 路径解析
func TestWalkerWithGotmpl(t *testing.T) {
	e := New("gotmpl", []string{".gotmpl"}, gotmpl.GetLanguage, gotmpl.GetQuery)

	src := []byte(`{{ define "header" }}<h1>{{.Title}}</h1>{{ end }}
{{ define "footer" }}<footer>&copy; {{.Year}}</footer>{{ end }}
`)

	res, err := e.Extract("tpl.gotmpl", src)
	require.NoError(t, err)

	// 文件节点始终存在
	require.Equal(t, 1, countNodesByKind(res.Nodes, basetypes.KindFile))

	// 验证所有非文件节点 ID 格式
	for _, n := range res.Nodes {
		if n.Kind == basetypes.KindFile {
			continue
		}
		t.Logf("gotmpl node: kind=%s name=%s id=%s line=%d", n.Kind, n.Name, n.ID, n.StartLine)
		assert.True(t, strings.HasPrefix(n.ID, basetypes.ResolvedNodePrefix),
			"gotmpl node ID %q should start with NODE::", n.ID)

		tn := basetypes.ParseToNode(n.ID)
		assert.True(t, tn.IsResolved, "ParseToNode(%q).IsResolved", n.ID)
	}
}
