package lexical

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/cpp"
)

// TestRecoveredEnumDeclaratorRejectsMissingNames preserves enumerators without inventing zero-width fields.
func TestRecoveredEnumDeclaratorRejectsMissingNames(t *testing.T) {
	for _, source := range []string{"class A { enum { VALUE = 1 }; };", "class A { enum Mode { VALUE = 1 }; };", "class API A { public: enum { VALUE = 1 }; };"} {
		t.Run(source, func(t *testing.T) {
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(grammar.GetLanguage()))
			tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			snapshot := Build(tree.RootNode(), []byte(source))
			_, err = shared.New(snapshot)
			require.NoError(t, err)
			found := false
			for _, binding := range snapshot.Bindings {
				require.NotEmpty(t, binding.Name)
				if binding.Name == "VALUE" {
					found = true
				}
			}
			require.True(t, found, "real enumerator must survive recovery")
		})
	}
}
