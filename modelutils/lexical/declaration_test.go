package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestContainsDeclaration verifies exact identities, range fallback and unknown coordinates.
func TestContainsDeclaration(t *testing.T) {
	for _, test := range []struct {
		name string
		node *basetypes.Node
		at   basetypes.LexicalPosition
		want bool
	}{
		{"nil", nil, point(2, 3), false},
		{"exact start with unknown end", &basetypes.Node{StartLine: 2, StartCol: 3, EndLine: 2}, point(2, 3), true},
		{"identity", &basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalDeclaration: "2:3"}}, point(2, 3), true},
		{"identity mismatch", &basetypes.Node{StartLine: 2, EndLine: 2, EndCol: 10, Meta: map[string]any{basetypes.MetaLexicalDeclaration: "2:4"}}, point(2, 3), false},
		{"range", &basetypes.Node{StartLine: 2, StartCol: 1, EndLine: 2, EndCol: 10}, point(2, 3), true},
		{"before range", &basetypes.Node{StartLine: 2, StartCol: 5, EndLine: 2, EndCol: 10}, point(2, 3), false},
		{"after range", &basetypes.Node{StartLine: 2, StartCol: 1, EndLine: 2, EndCol: 2}, point(2, 3), false},
		{"other line", &basetypes.Node{StartLine: 1, EndLine: 3, EndCol: 10}, point(2, 3), false},
		{"multiline", &basetypes.Node{StartLine: 2, StartCol: 1, EndLine: 3}, point(2, 3), true},
		{"unknown", &basetypes.Node{StartLine: 2, EndLine: 2, EndCol: 10}, point(2, 0), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, ContainsDeclaration(test.node, []basetypes.LexicalPosition{test.at}))
		})
	}
}
