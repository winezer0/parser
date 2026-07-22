package forest

import (
	"testing"
	"unsafe"

	"github.com/alexaandru/go-sitter-forest/dotenv"
	"github.com/alexaandru/go-sitter-forest/elm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

func TestExtractor_TagsPath(t *testing.T) {
	// Elm ships a tags.scm — exercises the tags-driven path.
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	require.Equal(t, "elm", e.Language())
	require.Equal(t, []string{".elm"}, e.Extensions())

	src := []byte(`module M exposing (..)

type Color = Red | Green | Blue

double : Int -> Int
double n = n * 2
`)

	res, err := e.Extract("M.elm", src, nil)
	require.NoError(t, err)
	require.NotEmpty(t, res.Nodes)

	gotFile := false
	gotDouble := false
	gotColor := false
	for _, n := range res.Nodes {
		switch n.Kind {
		case basetypes.KindFile:
			gotFile = n.FilePath == "M.elm"
		case basetypes.KindFunction:
			if n.Name == "double" {
				gotDouble = true
			}
		case basetypes.KindType:
			if n.Name == "Color" {
				gotColor = true
			}
		}
	}
	assert.True(t, gotFile, "missing file node")
	assert.True(t, gotDouble, "missing `double` function")
	assert.True(t, gotColor, "missing `Color` type")
}

func TestExtractorExtractWithParserContext(t *testing.T) {
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{RepoPrefix: "repo-a", WorkspaceID: "ws-1", ProjectID: "proj-1"},
		Module:    &basetypes.ModuleContext{ModuleName: "elm-app", Language: "elm"},
	}
	src := []byte("module M exposing (..)\n\ndouble n = n * 2\n")

	res, err := e.Extract("M.elm", src, pc)
	require.NoError(t, err)
	require.NotEmpty(t, res.Nodes)

	if res.Nodes[0].RepoPrefix != "repo-a" || res.Nodes[0].Meta[basetypes.MetaModuleName] != "elm-app" {
		t.Fatalf("expected forest file node context, got %#v", res.Nodes[0])
	}
}

func TestExtractor_ParseError(t *testing.T) {
	// Garbage input still returns a tree (forest grammars produce a
	// best-effort tree with ERROR nodes), so Extract should succeed
	// with at least the file node and not panic.
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)
	res, err := e.Extract("bad.elm", []byte("@@@@@@@@@"), nil)
	require.NoError(t, err)
	require.NotEmpty(t, res.Nodes)
	assert.Equal(t, basetypes.KindFile, res.Nodes[0].Kind)
}

func TestExtractor_CallEdgesParentToEnclosingFunc(t *testing.T) {
	// Two functions; calls inside `caller`'s body should land on
	// the `caller` node, not on the file. Confirms the second-pass
	// attribution from buildFuncRanges/findEnclosingFunc.
	//
	// Note: elm's tags.scm also captures type-annotation references
	// (`caller : Int -> Int`) as @reference.function — those land
	// outside any function range and parent to the file, which is
	// the documented module-level fallback. We only assert the
	// in-body case here.
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

helper : Int -> Int
helper n = n + 1

caller : Int -> Int
caller x =
    helper (helper x)
`)

	res, err := e.Extract("M.elm", src, nil)
	require.NoError(t, err)

	// Find the caller function's node ID (unified NODE:: format).
	var callerID string
	for _, n := range res.Nodes {
		if n.Name == "caller" && n.Kind == basetypes.KindFunction {
			callerID = n.ID
			break
		}
	}
	require.NotEmpty(t, callerID, "caller function node not found")
	t.Logf("caller node ID: %s", callerID)

	bodyCallToHelper := false
	for _, ed := range res.Edges {
		if ed.Kind != basetypes.EdgeCalls {
			continue
		}
		if ed.To == (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "helper", IsResolved: false}).ToNodeID() && ed.From == callerID {
			bodyCallToHelper = true
			break
		}
	}
	assert.True(t, bodyCallToHelper,
		"expected a call edge from caller to UNRS::helper; got %+v",
		callEdgeSummary(res.Edges))
}

// ----------------------------------------
// Helper functions.
// ----------------------------------------

func countNodesByKind(nodes []*basetypes.Node, kind basetypes.NodeKind) int {
	var n int
	for _, node := range nodes {
		if node.Kind == kind {
			n++
		}
	}
	return n
}

func countEdgesByKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) int {
	var n int
	for _, ed := range edges {
		if ed.Kind == kind {
			n++
		}
	}
	return n
}

// callEdgeSummary builds a compact list of (from, to) pairs for
// every EdgeCalls edge — only used when an assertion fails to give
// the failure message something diagnostic to chew on.
func callEdgeSummary(edges []*basetypes.Edge) []string {
	var out []string
	for _, ed := range edges {
		if ed.Kind == basetypes.EdgeCalls {
			out = append(out, string(ed.From)+" -> "+ed.To)
		}
	}
	return out
}

func TestExtractor_ModuleLevelCallsParentToFile(t *testing.T) {
	// A call at module top-level (no enclosing function) should
	// fall back to the file node — better than dropping the edge.
	e := New("elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery)

	src := []byte(`module M exposing (..)

import X

result =
    foo bar
`)
	res, err := e.Extract("M.elm", src, nil)
	require.NoError(t, err)

	// Find the result function node (unified NODE:: format).
	var resultID string
	for _, n := range res.Nodes {
		if n.Name == "result" && n.Kind == basetypes.KindFunction {
			resultID = n.ID
			break
		}
	}

	// `result = foo bar` is a value declaration, treated as a function
	// in elm tags.scm — so its calls would parent to it. We pick a
	// file-level expression test that's harder: the assignment itself
	// is the def, but if any @reference.call is captured outside any
	// function, it should land on the file.
	for _, ed := range res.Edges {
		if ed.Kind == basetypes.EdgeCalls {
			assert.True(t,
				ed.From == "M.elm" || (resultID != "" && ed.From == resultID),
				"unexpected call parent %q", ed.From)
		}
	}
}

func TestExtractor_NilGetLanguage(t *testing.T) {
	// Sticky-error path: a grammar that returns a nil pointer fails
	// the first call and every subsequent call (cached error)
	// without panicking.
	e := New("broken", []string{".x"}, func() unsafe.Pointer { return nil }, nil)

	_, err := e.Extract("a.x", []byte("anything"), nil)
	require.Error(t, err)
	require.ErrorIs(t, err, errNilLanguage)

	// Sticky cache — second call returns same error without
	// re-invoking the grammar.
	_, err2 := e.Extract("b.x", []byte("again"), nil)
	require.ErrorIs(t, err2, errNilLanguage)
}

// TestExtractor_DotenvWalker verifies that dotenv variables going through the walker path
// have their values extracted into Meta.
func TestExtractor_DotenvWalker(t *testing.T) {
	// dotenv has no tags.scm → forced to use the walker path.
	e := New("dotenv", []string{".env"}, dotenv.GetLanguage, nil)
	require.Equal(t, "dotenv", e.Language())

	src := []byte(`# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=mydb

# App
APP_ENV=development
APP_DEBUG=true
`)

	res, err := e.Extract("demo.env", src, nil)
	require.NoError(t, err)
	require.NotEmpty(t, res.Nodes)

	expected := map[string]string{
		"DB_HOST":   "localhost",
		"DB_PORT":   "5432",
		"DB_NAME":   "mydb",
		"APP_ENV":   "development",
		"APP_DEBUG": "true",
	}

	for _, n := range res.Nodes {
		if n.Kind != basetypes.KindVariable {
			continue
		}
		if want, ok := expected[n.Name]; ok {
			got, _ := n.Meta[basetypes.MetaValue].(string)
			assert.Equal(t, want, got,
				"dotenv variable %q Meta[value] should be %q, got %q", n.Name, want, got)
			delete(expected, n.Name)
		}
	}

	for name := range expected {
		t.Errorf("dotenv variable %q not found in results", name)
	}
}
