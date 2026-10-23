package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGoLexicalConsumerBoundaries preserves missing-syntax behavior after the shared contract change.
func TestGoLexicalConsumerBoundaries(t *testing.T) {
	require.Zero(t, goBindingPosition(nil))
	require.False(t, goImportAliasShadowedAt(nil, nil, "fmt"))
	typ, occupied := lookupGoTypeBinding(nil, nil, nil, "value")
	require.Empty(t, typ)
	require.False(t, occupied)
	require.Nil(t, enclosingGoBindingScope(nil))
}
