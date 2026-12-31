package java

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsitter"
	javaGrammar "github.com/winezer0/parser/tsitter/java"
)

type javaLexicalMatrix struct {
	Version int
	Cases   []javaLexicalCase
}
type javaLexicalCase struct {
	File                 string
	Complete, Diagnostic bool
	Declarations         map[string]basetypes.LexicalPosition
	Probes               []javaLexicalProbe
	Calls                []javaLexicalCall
	Accesses             []javaLexicalAccess
}
type javaLexicalProbe struct {
	ID, Name, Namespace, State, Kind, Declaration string
	At                                            basetypes.LexicalPosition
	Additional                                    []string
}
type javaLexicalCall struct {
	At                               basetypes.LexicalPosition
	Declaration, Signature, Receiver string
}
type javaLexicalAccess struct {
	At                basetypes.LexicalPosition
	Declaration, Kind string
}

// loadJavaLexicalMatrix loads independent coordinates shared by the J2 and J3 gates.
func loadJavaLexicalMatrix(t *testing.T) (javaLexicalMatrix, string) {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dir := filepath.Join(filepath.Dir(filename), "../../../vulndemo/others/builtin-binding/java")
	if root := os.Getenv("MGSAST_TEST_VULNDEMO_ROOT"); root != "" {
		dir = filepath.Join(root, "others/builtin-binding/java")
	}
	data, err := os.ReadFile(filepath.Join(dir, "matrix.json"))
	require.NoError(t, err)
	var matrix javaLexicalMatrix
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&matrix))
	require.Equal(t, 1, matrix.Version)
	require.Len(t, matrix.Cases, 10)
	return matrix, dir
}

// TestJavaLexicalMatrixGrammar checks every oracle coordinate against the installed grammar.
func TestJavaLexicalMatrixGrammar(t *testing.T) {
	matrix, dir := loadJavaLexicalMatrix(t)
	for _, tc := range matrix.Cases {
		t.Run(tc.File, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, tc.File))
			require.NoError(t, err)
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(javaGrammar.GetLanguage()))
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			require.False(t, tree.RootNode().HasError(), "%s", tree.RootNode().String())
			tokens := javaMatrixTokens(tree.RootNode(), source)
			for id, at := range tc.Declarations {
				require.NotEmpty(t, tokens[at], "declaration %s at %+v", id, at)
			}
			for _, probe := range tc.Probes {
				javaAssertMatrixProbe(t, tc, probe, tokens)
			}
			for _, call := range tc.Calls {
				javaAssertMatrixCall(t, tc, call, tree.RootNode(), source)
			}
			for _, access := range tc.Accesses {
				require.Equal(t, tokens[tc.Declarations[access.Declaration]], tokens[access.At])
				require.Equal(t, string(basetypes.EdgeReads), access.Kind)
			}
		})
	}
}

// javaMatrixTokens indexes identifier starts with public coordinate conversion helpers.
func javaMatrixTokens(root *tsitter.Node, source []byte) map[basetypes.LexicalPosition]string {
	tokens := map[basetypes.LexicalPosition]string{}
	javasyntax.Walk(root, func(node *tsitter.Node) bool {
		if node.Type() == "identifier" || node.Type() == "type_identifier" {
			point := node.StartPoint()
			at := basetypes.LexicalPosition{
				Line:   basetypes.SourceLineFromTreeSitterRow(point.Row),
				Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column),
			}
			tokens[at] = node.Content(source)
		}
		return true
	})
	return tokens
}

// javaAssertMatrixProbe rejects dangling identities and namespace or state typos.
func javaAssertMatrixProbe(t *testing.T, tc javaLexicalCase, probe javaLexicalProbe, tokens map[basetypes.LexicalPosition]string) {
	t.Helper()
	require.NotEmpty(t, probe.ID)
	require.Equal(t, probe.Name, tokens[probe.At], probe.ID)
	require.Contains(t, []string{"value", "type", "method"}, probe.Namespace)
	require.Contains(t, []string{"bound", "uninitialized", "absent", "unknown"}, probe.State)
	if probe.Declaration == "" {
		require.Contains(t, []string{"absent", "unknown"}, probe.State)
		require.Empty(t, probe.Kind)
		return
	}
	require.NotEmpty(t, probe.Kind)
	require.Equal(t, probe.Name, tokens[tc.Declarations[probe.Declaration]], probe.ID)
	for _, id := range probe.Additional {
		require.Equal(t, probe.Name, tokens[tc.Declarations[id]], probe.ID)
		require.NotEqual(t, tc.Declarations[probe.Declaration], tc.Declarations[id])
	}
}

// javaAssertMatrixCall verifies full declaration signatures and explicit receivers.
func javaAssertMatrixCall(t *testing.T, tc javaLexicalCase, call javaLexicalCall, root *tsitter.Node, source []byte) {
	t.Helper()
	foundDeclaration, foundCall := false, false
	javasyntax.Walk(root, func(node *tsitter.Node) bool {
		name := node.ChildByFieldName("name")
		if name == nil {
			return true
		}
		point := name.StartPoint()
		at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(point.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column)}
		if node.Type() == "method_declaration" && at == tc.Declarations[call.Declaration] {
			var types []string
			parameters := javasyntax.FormalParameters(node)
			for i := 0; i < int(parameters.NamedChildCount()); i++ {
				types = append(types, javasyntax.ParameterDeclaredType(parameters.NamedChild(i), source))
			}
			require.Equal(t, call.Signature, name.Content(source)+"("+strings.Join(types, ",")+")")
			foundDeclaration = true
		}
		if node.Type() == "method_invocation" && at == call.At {
			receiver := ""
			if object := node.ChildByFieldName("object"); object != nil {
				receiver = object.Content(source)
			}
			require.Equal(t, call.Receiver, receiver)
			foundCall = true
		}
		return true
	})
	require.True(t, foundDeclaration, "target declaration %+v", call)
	require.True(t, foundCall, "call site %+v", call)
}
