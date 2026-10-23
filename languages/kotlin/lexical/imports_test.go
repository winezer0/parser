package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestImportEnvironmentsRespectExplicitNamesAndWildcardUncertainty checks import precedence.
func TestImportEnvironmentsRespectExplicitNamesAndWildcardUncertainty(t *testing.T) {
	for _, tc := range []struct {
		name, source, local, bindingKind, state, kind string
	}{
		{"named alias", "import other.work as run\nfun caller() { run() }", "run", basetypes.ImportBindingKindNamed, basetypes.LexicalBound, basetypes.LexicalImport},
		{"wildcard unknown", "import other.*\nfun caller() { run() }", "*", basetypes.ImportBindingKindWildcard, basetypes.LexicalUnknown, ""},
		{"package declaration beats wildcard", "import other.*\nfun run(value: Int = 1) {}\nfun caller() { run() }", "*", basetypes.ImportBindingKindWildcard, basetypes.LexicalBound, basetypes.LexicalFunction},
		{"explicit import precedes package", "import other.work as run\nfun run(value: Int = 1) {}\nfun caller() { run() }", "run", basetypes.ImportBindingKindNamed, basetypes.LexicalBound, basetypes.LexicalImport},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fact := basetypes.ImportBindingFact{LocalName: tc.local, BindingKind: tc.bindingKind, StartLine: 1, StartCol: 1}
			index, err := shared.New(buildTestFacts(t, tc.source, "caller.kt", fact))
			require.NoError(t, err)
			got := index.Lookup("run", callPosition(tc.source))
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
			if tc.kind == basetypes.LexicalImport {
				require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 1}, got.Binding.Declaration)
			}
		})
	}
}
