package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestFileBindingsSeparatesPackageDeclarationsFromImportAndLocalScopes checks layered lookup environments.
func TestFileBindingsSeparatesPackageDeclarationsFromImportAndLocalScopes(t *testing.T) {
	b := NewBuilder(point(1, 1), point(20, 1))
	pkg := b.AddScope(1, basetypes.LexicalPackage, point(1, 1), point(20, 1))
	imports := b.AddScope(pkg, basetypes.LexicalBlock, point(1, 1), point(20, 1))
	local := b.AddScope(imports, basetypes.LexicalFunction, point(3, 1), point(10, 1))
	for _, scope := range []int{pkg, imports, local} {
		at := point(3, 1)
		b.AddBinding(basetypes.LexicalBindingFact{Name: "run", ScopeID: scope, Kind: basetypes.LexicalFunction, Declaration: at, VisibleFrom: at, InitializedAt: &at})
	}
	index, err := New(b.Snapshot)
	require.NoError(t, err)
	bindings, complete := index.FileBindings()
	require.True(t, complete)
	require.Equal(t, b.Snapshot.Bindings[:1], bindings)
	require.Equal(t, local, index.Lookup("run", point(4, 1)).Binding.ScopeID)
	require.Equal(t, imports, index.Lookup("run", point(11, 1)).Binding.ScopeID)
}
