package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestNamespaceDeclarationSpaces shares members without leaking body-local aliases.
func TestNamespaceDeclarationSpaces(t *testing.T) {
	for _, tc := range []struct{ name, source, query, state string }{
		{"same namespace", "namespace N { class A {} } namespace N { class B { void F() { Use(A); } } }", "A", basetypes.LexicalBound},
		{"different namespace", "namespace N { class A {} } namespace M { class B { void F() { Use(A); } } }", "A", basetypes.LexicalAbsent},
		{"nested qualified namespace", "namespace N { namespace M { class A {} } } namespace N.M { class B { void F() { Use(A); } } }", "A", basetypes.LexicalBound},
		{"alias not member", "namespace N { using A = External; } namespace N { class B { void F() { Use(A); } } }", "A", basetypes.LexicalAbsent},
		{"type parameter not member", "namespace N { class A<T> {} } namespace N { class B { void F() { Use(T); } } }", "T", basetypes.LexicalAbsent},
		{"duplicate type unknown", "namespace N { class A {} } namespace N { class A {} class B { void F() { Use(A); } } }", "A", basetypes.LexicalUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			got := index.LookupNamespace(tc.query, basetypes.LexicalNamespaceType, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "Use") + 1})
			require.Equal(t, tc.state, got.State)
			if tc.state == basetypes.LexicalBound {
				require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "A {}") + 1}, got.Binding.Declaration)
			}
		})
	}
}
