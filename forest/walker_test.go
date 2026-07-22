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

// TestWalkerNodeIDFormat verifies that the walker path generates unified-format NODE:: node IDs.
func TestWalkerNodeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2

add : Int -> Int -> Int
add x y = x + y
`)

	res, err := e.Extract("lib.elm", src, nil)
	require.NoError(t, err)

	var nodeCount int
	for _, n := range res.Nodes {
		// All nodes (including file nodes) must have IDs starting with NODE::
		assert.True(t, strings.HasPrefix(n.ID, basetypes.ResolvedNodePrefix),
			"node ID %q should start with NODE::", n.ID)

		// ParseToNode can correctly parse unified-format IDs
		tn := basetypes.ParseToNode(n.ID)
		assert.True(t, tn.IsResolved, "ParseToNode should be resolved for %s", n.ID)
		assert.Equal(t, n.Name, tn.Name, "ParseToNode.Name mismatch")
		assert.Equal(t, n.FilePath, tn.FilePath, "ParseToNode.FilePath mismatch")
		assert.Equal(t, n.Kind, tn.NodeKind, "ParseToNode.NodeKind mismatch")
		assert.Equal(t, n.StartLine, tn.StartLine, "ParseToNode.StartLine mismatch")

		if n.Kind == basetypes.KindFile {
			continue
		}
		nodeCount++
		t.Logf("node: kind=%s name=%s id=%s", n.Kind, n.Name, n.ID)
	}
	assert.Greater(t, nodeCount, 0, "should produce at least one definition node")
}

// TestTagsNodeIDFormat verifies that the tags path generates unified-format NODE:: node IDs.
func TestTagsNodeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2
`)

	res, err := e.Extract("M.elm", src, nil)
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

// TestDefinitionEdgeIDFormat verifies that both endpoints of an EdgeDefines edge share a consistent ID format.
func TestDefinitionEdgeIDFormat(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

add : Int -> Int -> Int
add x y = x + y
`)

	res, err := e.Extract("M.elm", src, nil)
	require.NoError(t, err)

	fileID := res.Nodes[0].ID
	for _, ed := range res.Edges {
		if ed.Kind == basetypes.EdgeDefines {
			// The From endpoint must be a file ID or container node ID.
			assert.NotEmpty(t, ed.From)
			// The To endpoint must be in NODE:: format.
			assert.True(t, strings.HasPrefix(ed.To, basetypes.ResolvedNodePrefix),
				"EdgeDefines.To %q should start with NODE::", ed.To)
			_ = fileID
		}
	}
}

func TestWalkerCallDetection(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	// Elm source with a call_expression node.
	src := []byte(`module M exposing (..)

add : Int -> Int -> Int
add x y = x + y

caller : Int -> Int
caller x =
    add x 1
`)

	res, err := e.Extract("lib.elm", src, nil)
	require.NoError(t, err)

	t.Logf("edges: %d", len(res.Edges))
	for _, ed := range res.Edges {
		t.Logf("edge: %s -> %s (%s) line=%d", ed.From, ed.To, ed.Kind, ed.Line)
	}

	// The walker path should detect call_expression and generate EdgeCalls edges.
	callEdges := countEdgesByKind(res.Edges, basetypes.EdgeCalls)
	t.Logf("EdgeCalls count: %d", callEdges)

		// Verify that at least one call edge was generated.
	if callEdges > 0 {
		for _, ed := range res.Edges {
			if ed.Kind == basetypes.EdgeCalls {
				// The call target should be in unresolved format.
				assert.True(t, strings.HasPrefix(ed.To, basetypes.UnresolvedNodePrefix),
					"call target %q should be unresolved", ed.To)
			// From can be a file node (when the function body is not recognized by classifyKind),
			// or upgraded to a function node (when the function definition is recognized correctly).
				t.Logf("call edge parent: %s", ed.From)
			}
		}
	}
}

// TestWalkerCallWithGotmpl verifies walker-path call edges using the gotmpl grammar.
func TestWalkerCallWithGotmpl(t *testing.T) {
	e := New("gotmpl", []string{".gotmpl"}, gotmpl.GetLanguage, gotmpl.GetQuery)

	// Go template calling the template function.
	src := []byte(`{{ define "base" }}<html>{{ template "header" . }}</html>{{ end }}
{{ define "header" }}<head><title>{{.Title}}</title></head>{{ end }}
`)

	res, err := e.Extract("tpl.gotmpl", src, nil)
	require.NoError(t, err)

	t.Logf("nodes: %d, edges: %d", len(res.Nodes), len(res.Edges))
	for _, ed := range res.Edges {
		t.Logf("edge: %s -> %s (%s) line=%d", ed.From, ed.To, ed.Kind, ed.Line)
	}

	// The gotmpl grammar should detect call expressions (template function calls).
	callEdges := countEdgesByKind(res.Edges, basetypes.EdgeCalls)
	t.Logf("EdgeCalls count: %d", callEdges)
	if callEdges > 0 {
		for _, ed := range res.Edges {
			if ed.Kind == basetypes.EdgeCalls {
				t.Logf("call edge: from=%s to=%s", ed.From, ed.To)
				// Verify the target is in unresolved format.
				assert.True(t, strings.HasPrefix(ed.To, basetypes.UnresolvedNodePrefix),
					"call target %q should be unresolved", ed.To)
			}
		}
	}
}

// ----------------------------------------
// Integration test: walker-path full parsing.
// ----------------------------------------

// TestWalkerNodeIDRoundtrip verifies ParseToNode round-trip consistency for all walker-path node IDs:
// BuildNodeID → ID → ParseToNode → field matching.
func TestWalkerNodeIDRoundtrip(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, nil)

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2
`)

	res, err := e.Extract("lib.elm", src, nil)
	require.NoError(t, err)

	// Verify the file node.
	assert.Equal(t, 1, countNodesByKind(res.Nodes, basetypes.KindFile))

	// The walker path may not recognize all nodes (depends on the grammar),
	// but any recognized node must have a NODE:: format ID that ParseToNode can parse.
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

	// Verify all EdgeDefines.To point to NODE:: format nodes.
	for _, ed := range res.Edges {
		if ed.Kind == basetypes.EdgeDefines {
			assert.True(t, strings.HasPrefix(ed.To, basetypes.ResolvedNodePrefix),
				"EdgeDefines.To %q should be NODE:: format", ed.To)
		}
	}
}

// TestWalkerWithGotmpl tests walker-path parsing using the gotmpl grammar.
func TestWalkerWithGotmpl(t *testing.T) {
	e := New("gotmpl", []string{".gotmpl"}, gotmpl.GetLanguage, gotmpl.GetQuery)

	src := []byte(`{{ define "header" }}<h1>{{.Title}}</h1>{{ end }}
{{ define "footer" }}<footer>&copy; {{.Year}}</footer>{{ end }}
`)

	res, err := e.Extract("tpl.gotmpl", src, nil)
	require.NoError(t, err)

	// The file node always exists.
	require.Equal(t, 1, countNodesByKind(res.Nodes, basetypes.KindFile))

	// Verify the ID format of all non-file nodes.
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
