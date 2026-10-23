package lexical

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestGoLexicalFixture covers declaration boundaries using the shared reusable fixture.
func TestGoLexicalFixture(t *testing.T) {
	source, err := os.ReadFile("../../../../vulndemo/others/builtin-binding/go-lexical/caller.go")
	require.NoError(t, err)
	facts := Build(source, nil)
	require.True(t, facts.Complete)
	index, err := shared.New(facts)
	require.NoError(t, err)
	count := 0
	for row, line := range strings.Split(string(source), "\n") {
		_, state, found := strings.Cut(line, "// lexical:")
		if !found {
			continue
		}
		column := strings.Index(line, "len(") + 1
		require.Positive(t, column)
		got := index.Lookup("len", basetypes.LexicalPosition{Line: row + 1, Column: column})
		require.Equal(t, strings.TrimSpace(state), got.State, "line %d: %s", row+1, line)
		count++
	}
	require.Greater(t, count, 25)
}

// TestGoLexicalFactsIncludeKindsAndIgnoreAssignment verifies symbol classification without type checking.
func TestGoLexicalFactsIncludeKindsAndIgnoreAssignment(t *testing.T) {
	source := []byte("package p\nimport alias \"fmt\"\nfunc F(p int) { x := 0; x, y := 1, 2; x = 3; const c = 0; type T int; _ = y; _ = c; _ = T(0) }\n")
	facts := Build(source, map[string]string{"alias": "fmt"})
	_, err := shared.New(facts)
	require.NoError(t, err)
	require.True(t, facts.Complete)
	names := map[string]int{}
	kinds := map[string]string{}
	for _, b := range facts.Bindings {
		names[b.Name]++
		kinds[b.Name] = b.Kind
	}
	require.Equal(t, 1, names["x"])
	require.Equal(t, 1, names["y"])
	require.Equal(t, basetypes.LexicalConstant, kinds["c"])
	require.Equal(t, basetypes.LexicalType, kinds["T"])
	require.Equal(t, basetypes.LexicalImport, kinds["alias"])
	require.Equal(t, basetypes.LexicalFunction, kinds["F"])
}

// TestGoPartialAndImportFactsRemainConservative verifies syntax and unknown import handling.
func TestGoPartialAndImportFactsRemainConservative(t *testing.T) {
	for _, source := range []string{"", "package p\nfunc F( {", "package p\nimport . \"fmt\"\n", "package p\nimport \"unknown/package\"\n"} {
		facts := Build([]byte(source), nil)
		require.False(t, facts.Complete)
	}
	facts := Build([]byte("package p\nimport \"fmt\"\nfunc F(){}\n"), map[string]string{"fmt": "fmt"})
	require.True(t, facts.Complete)
	_, err := shared.New(facts)
	require.NoError(t, err)
	facts = Build([]byte("package p\nimport \"fmt\"\nimport other \"fmt\"\n"), map[string]string{"fmt": "fmt", "other": "fmt"})
	require.True(t, facts.Complete)
	require.Equal(t, "fmt", facts.Bindings[0].Name)
	require.Equal(t, "other", facts.Bindings[1].Name)
}
