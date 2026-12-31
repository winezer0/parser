package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinCatalogConstruction preserves source shadowing and records actual imported constructor signatures.
func TestKotlinCatalogConstruction(t *testing.T) {
	for _, tc := range []struct {
		name, imported, declaration, body, want string
	}{
		{"client", "okhttp3.OkHttpClient", "", "val client = OkHttpClient()", "okhttp3/OkHttpClient"},
		{"alias", "okhttp3.OkHttpClient as Client", "", "val client = Client()", "okhttp3/OkHttpClient"},
		{"nested", "okhttp3.Request", "", "val builder = Request.Builder()", "okhttp3.Request/Builder"},
		{"source type", "okhttp3.OkHttpClient", "class OkHttpClient", "val client = OkHttpClient()", ""},
		{"parameter", "okhttp3.OkHttpClient", "", "val client = OkHttpClient()", ""},
		{"wrong import", "other.OkHttpClient", "", "val client = OkHttpClient()", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parameter := ""
			if tc.name == "parameter" {
				parameter = "OkHttpClient: () -> String"
			}
			source := "import " + tc.imported + "\n" + tc.declaration + "\nfun run(" + parameter + ") { " + tc.body + " }"
			result, err := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("construction.kt", []byte(source), nil)
			require.NoError(t, err)
			var actual string
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaIsConstructor] != true {
					continue
				}
				target := result.EdgeTargetIdentity(edge)
				if target.PkgName == "" {
					continue
				}
				actual = target.PkgName + "/" + target.Name
				require.Equal(t, basetypes.KindMethod, target.NodeKind)
				require.NotNil(t, target.ArgCount)
				require.Equal(t, "0", target.ArgCount.String())
			}
			require.Equal(t, tc.want, actual)
		})
	}
}
