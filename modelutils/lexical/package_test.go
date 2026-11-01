package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestPackageEnvironment preserves shadowing, incompleteness, and per-file declaration identity.
func TestPackageEnvironment(t *testing.T) {
	b := NewBuilder(point(1, 1), point(10, 1))
	scope := b.AddScope(1, basetypes.LexicalPackage, point(1, 1), point(10, 1))
	at := point(2, 1)
	b.AddBinding(basetypes.LexicalBindingFact{Name: "auth", Kind: basetypes.LexicalFunction, ScopeID: scope, Declaration: at, VisibleFrom: at, InitializedAt: &at})
	index, err := New(b.Snapshot)
	require.NoError(t, err)
	pkg := NewPackage()
	pkg.AddFile("src/auth.go", index)
	absent := basetypes.LexicalLookup{State: basetypes.LexicalAbsent}
	require.Equal(t, basetypes.LexicalBound, pkg.Lookup("auth", basetypes.LanguageGo, absent).State)
	require.Equal(t, absent, pkg.Lookup("missing", basetypes.LanguageGo, absent))
	require.Equal(t, absent, pkg.Lookup("auth", basetypes.LanguageJava, absent))
	shadowed := basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	require.Equal(t, shadowed, pkg.Lookup("auth", basetypes.LanguageGo, shadowed))
	require.Equal(t, []basetypes.LexicalPosition{point(2, 1)}, pkg.Declarations("auth", "src\\auth.go"))
	positions := pkg.Declarations("auth", "src/auth.go")
	positions[0] = point(9, 1)
	require.Equal(t, []basetypes.LexicalPosition{point(2, 1)}, pkg.Declarations("auth", "src/auth.go"))
	pkg.AddFile("src/excluded.go", nil)
	require.Equal(t, basetypes.LexicalUnknown, pkg.Lookup("auth", basetypes.LanguageGo, absent).State)
	require.Nil(t, (*Package)(nil).Declarations("auth", "src/auth.go"))
	require.Equal(t, basetypes.LexicalUnknown, (*Package)(nil).Lookup("auth", basetypes.LanguageGo, absent).State)
	require.Equal(t, PackageIdentity("s", "a/one.kt", "p", basetypes.LanguageKotlin), PackageIdentity("s", "b/two.kt", "p", basetypes.LanguageKotlin))
	require.NotEqual(t, PackageIdentity("s", "a/one.go", "p", basetypes.LanguageGo), PackageIdentity("s", "b/two.go", "p", basetypes.LanguageGo))
}
