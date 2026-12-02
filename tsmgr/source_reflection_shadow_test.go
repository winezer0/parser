package tsmgr

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/pipeline"
)

// TestSourceMethodsDoNotBecomeReflectionCalls protects nominal source methods sharing reflection API names.
// This core source-evidence gate also runs in short mode.
func TestSourceMethodsDoNotBecomeReflectionCalls(t *testing.T) {
	registry := NewRegistry()
	require.NoError(t, registry.RegisterAllWithOptions(pipeline.FullValueFlowOptions()))
	t.Cleanup(func() { require.NoError(t, registry.Close()) })
	_, currentFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	root := filepath.Join(filepath.Dir(currentFile), "..", "..", "vulndemo", "others", "dynamic-call-evidence", "reflection")
	for _, test := range []struct{ file, method string }{
		{"go/source.go", "Call"}, {"java/Fake.java", "invoke"},
		{"csharp/Fake.cs", "Invoke"}, {"kotlin/source.kt", "invoke"},
		{"rust/source.rs", "call"},
		{"php/source.php", "call_user_func"},
	} {
		t.Run(test.file, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(test.file)))
			require.NoError(t, err)
			extractor, ok := registry.GetByExtension(filepath.Ext(test.file))
			require.True(t, ok)
			result, err := extractor.Extract(filepath.Base(test.file), source, nil)
			require.NoError(t, err)
			require.NotNil(t, result.LexicalSnapshot)
			require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Release)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				require.Empty(t, dynamicdispatch.FactFromEdge(edge).Mechanism, "%s", edge.To)
				found = found || basetypes.ToNodeFromID(edge.To).SymbolName() == test.method
			}
			require.True(t, found, "actual source method must remain a structural call")
		})
	}
}
