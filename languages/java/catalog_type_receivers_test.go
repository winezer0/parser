package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaNestedCatalogTypeReceiver preserves type imports without promoting value or source homonyms.
func TestJavaNestedCatalogTypeReceiver(t *testing.T) {
	for _, test := range []struct {
		name, prefix, declaration, receiver string
		known                               bool
	}{
		{"imported nested type", "import java.net.http.HttpResponse;", "", "HttpResponse.BodyHandlers", true},
		{"value shadows type", "import java.net.http.HttpResponse;", "Object HttpResponse;", "HttpResponse.BodyHandlers", false},
		{"source type", "", "static class HttpResponse { static class BodyHandlers {} }", "HttpResponse.BodyHandlers", false},
		{"wrong package", "import example.HttpResponse;", "", "HttpResponse.BodyHandlers", false},
		{"unknown nested type", "import java.net.http.HttpResponse;", "", "HttpResponse.OtherHandlers", false},
		{"computed receiver", "import java.net.http.HttpResponse;", "", "make().BodyHandlers", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := test.prefix + "\nclass User {\n" + test.declaration + "\nObject run() { return " + test.receiver + ".ofString(); }\n}"
			result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("nested.java", []byte(source), nil)
			require.NoError(t, err)
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "ofString" {
					continue
				}
				found = true
				if test.known {
					require.Equal(t, "BodyHandlers", edge.Meta[basetypes.MetaReceiverType])
					require.Equal(t, "java.net.http.HttpResponse", edge.Meta[basetypes.MetaImportPath])
				} else {
					require.NotEqual(t, "java.net.http.HttpResponse", edge.Meta[basetypes.MetaImportPath])
				}
			}
			require.True(t, found)
		})
	}
}
