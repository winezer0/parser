package lexical

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

func TestMacroNamespaceRejectsPreviousWire(t *testing.T) {
	facts := namespaceFacts()
	wire, err := Encode(facts)
	require.NoError(t, err)
	require.Contains(t, wire, `"namespace":"macro"`)
	previous := strings.Replace(wire, fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion), fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion-1), 1)
	require.NotEqual(t, wire, previous)
	_, err = Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: previous}})
	require.Error(t, err)
	index, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalBound, index.LookupNamespace("Item", basetypes.LexicalNamespaceMacro, point(8, 1)).State)
}
