package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestGoSemanticMajorImportName retains explicit names and rejects malformed version guesses.
func TestGoSemanticMajorImportName(t *testing.T) {
	for _, test := range []struct{ path, name string }{
		{"github.com/go-resty/resty/v2", "resty"}, {"example.com/lib/v3", "lib"},
		{"example.com/lib/version", "version"}, {"example.com/lib/v1", "v1"}, {"fmt", "fmt"},
	} {
		require.Equal(t, test.name, goDefaultImportName(test.path))
	}
}

// TestGoRestyBindingsPreserveLexicalShadowing checks factory chains, aliases and local receiver isolation.
func TestGoRestyBindingsPreserveLexicalShadowing(t *testing.T) {
	source := []byte(`package sample
import "github.com/go-resty/resty/v2"
type local struct{}
func (local) Get(string) {}
func use(url string) {
 response, _ := resty.New().R().Get(url)
 alias := response
 _ = alias.RawBody()
 { resty := local{}; resty.Get(url) }
}
`)
	result, err := NewGoExtractor().Run("resty.go", source, nil)
	require.NoError(t, err)
	seen := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := result.EdgeTargetIdentity(edge)
		if edge.Line == 7 {
			require.Equal(t, "Request", edge.Meta[basetypes.MetaReceiverType])
		}
		if target.Name == "RawBody" {
			seen["alias"], _ = edge.Meta[basetypes.MetaReceiverType].(string)
		}
		if edge.Line == 10 && target.Name == "Get" {
			require.NotEqual(t, "github.com/go-resty/resty/v2", edge.Meta[basetypes.MetaImportPath])
		}
	}
	require.Equal(t, "Response", seen["alias"])
}
