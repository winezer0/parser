package java

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestHandlerClose releases compiled queries and accepts absent handler state.
func TestHandlerClose(t *testing.T) {
	t.Run("nil handler", func(t *testing.T) {
		var handler *JavaHandler
		require.NoError(t, handler.Close())
	})
	t.Run("no query", func(t *testing.T) { require.NoError(t, (&JavaHandler{}).Close()) })
	t.Run("compiled query", func(t *testing.T) { require.NoError(t, NewJavaHandler().Close()) })
}

// TestTemporalConfigurationReplacement keeps mutable configuration at the composition root.
func TestTemporalConfigurationReplacement(t *testing.T) {
	handler := &JavaHandler{}
	handler.SetTemporalInvokers([]string{"Invoker"}, []string{"Call"})
	require.Equal(t, map[string]bool{"Invoker": true}, handler.javaInvokers)
	require.Equal(t, map[string]bool{"Call": true}, handler.javaInvokerMethods)
	handler.SetTemporalInvokers(nil, nil)
	require.Empty(t, handler.javaInvokers)
	require.Nil(t, handler.javaInvokerMethods)
}
