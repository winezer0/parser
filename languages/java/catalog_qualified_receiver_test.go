package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaQualifiedCatalogReceiver requires an actual declared type and rejects source qualifier occupancy.
func TestJavaQualifiedCatalogReceiver(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, declared, want string
	}{
		{"qualified", "", "okhttp3.Call", "Call"},
		{"unknown", "", "unknown.Call", ""},
		{"source qualifier", "class okhttp3 { static class Call {} }", "okhttp3.Call", ""},
		{"array", "", "okhttp3.Call[]", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + " class Flow { void run(" + tc.declared + " value) { value.execute(); } }"
			result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("qualified.java", []byte(source), nil)
			require.NoError(t, err)
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "execute" {
					continue
				}
				found = true
				if tc.want == "" {
					require.Empty(t, edge.Meta[basetypes.MetaImportPath])
				} else {
					require.Equal(t, tc.want, edge.Meta[basetypes.MetaReceiverType])
					require.Equal(t, "okhttp3", edge.Meta[basetypes.MetaImportPath])
				}
			}
			require.True(t, found)
		})
	}
}
