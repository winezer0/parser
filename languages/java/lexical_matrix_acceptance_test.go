package java

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestJavaLexicalMatrixAcceptance is the explicit red gate for the Java fact producer.
func TestJavaLexicalMatrixAcceptance(t *testing.T) {
	matrix, dir := loadJavaLexicalMatrix(t)
	for _, tc := range matrix.Cases {
		t.Run(tc.File, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, tc.File))
			require.NoError(t, err)
			result, err := NewJavaExtractor().Extract(tc.File, source, nil)
			require.NoError(t, err)
			require.NotNil(t, result.LexicalSnapshot, "J3 must produce Java lexical facts")
			require.Equal(t, basetypes.LexicalVersion, result.LexicalSnapshot.Version)
			require.Equal(t, tc.Complete, result.LexicalSnapshot.Complete)
			require.Equal(t, tc.Diagnostic, len(result.LexicalSnapshot.Diagnostics) > 0)
			index, err := lexical.New(result.LexicalSnapshot)
			require.NoError(t, err)
			for _, probe := range tc.Probes {
				t.Run(probe.ID, func(t *testing.T) {
					got := index.LookupNamespace(probe.Name, probe.Namespace, probe.At)
					require.Equal(t, probe.State, got.State)
					if probe.Declaration == "" {
						require.Empty(t, got.Binding.Name, "an uncertain boundary must not invent a declaration")
						return
					}
					require.Equal(t, probe.Name, got.Binding.Name)
					require.Equal(t, probe.Namespace, got.Binding.Namespace)
					require.Equal(t, probe.Kind, got.Binding.Kind)
					require.Equal(t, tc.Declarations[probe.Declaration], got.Binding.Declaration)
					var additional []basetypes.LexicalPosition
					for _, id := range probe.Additional {
						additional = append(additional, tc.Declarations[id])
					}
					require.ElementsMatch(t, additional, got.Binding.AdditionalDeclarations)
				})
			}
		})
	}
}
