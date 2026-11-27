package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestGoPackageInitializerReference preserves package-level value uses without callable reads.
func TestGoPackageInitializerReference(t *testing.T) {
	const source = "package p\nvar namespace = \"app\"\nvar options = Options{Namespace: namespace}\n"
	result, err := NewGoExtractor().Extract("unit.go", []byte(source), nil)
	require.NoError(t, err)
	var found bool
	for _, edge := range result.Edges {
		if edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "namespace" {
			require.Equal(t, basetypes.EdgeReferences, edge.Kind)
			found = true
		}
	}
	require.True(t, found, "package initializer reference must be preserved")
}

// TestGoLexicalReadClassification keeps local name uses distinct from real package storage reads.
func TestGoLexicalReadClassification(t *testing.T) {
	const source = "package p\nvar Global string\nfunc log(value string) {}\nfunc f(param string) { local := param; log(local); log(param); log(Global) }\n"
	result, err := NewGoExtractor().Extract("unit.go", []byte(source), nil)
	require.NoError(t, err)
	got := map[string]basetypes.EdgeKind{}
	for _, edge := range result.Edges {
		name := basetypes.ToNodeFromID(edge.To).Name
		if (name == "local" || name == "param" || name == "Global") && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeReferences) {
			got[name] = edge.Kind
		}
	}
	require.Equal(t, map[string]basetypes.EdgeKind{"local": basetypes.EdgeReferences, "param": basetypes.EdgeReferences, "Global": basetypes.EdgeReads}, got)
}
