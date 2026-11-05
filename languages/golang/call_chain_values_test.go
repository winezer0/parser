package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoChainActualValues keeps nested receiver result occurrences distinct.
func TestGoChainActualValues(t *testing.T) {
	src := []byte(`package p
import "github.com/go-resty/resty/v2"
import "net/http"
func run(url string) { response, _ := resty.New().R().Get(url); _ = response.Body() }
func configured(url string) { client := resty.New(); client.OnAfterResponse(nil); response, _ := client.R().Get(url); _ = response.Body() }
func configureClient(client *resty.Client, value string) *resty.Client { client.SetHeader("X", value); return client }
var _ *http.Client
`)
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("chain.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	results := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo {
			results[edge.To] = true
		}
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "R" && target.Name != "Get" {
			continue
		}
		values := basetypes.CallReceiverValues(edge.Meta)
		require.Len(t, values, 1)
		if target.Name == "Get" || basetypes.ToNodeFromID(edge.From).Name == "run" {
			require.True(t, results[values[0]], "receiver must have its own actual result binding")
		}
		if target.Name == "Get" {
			require.Equal(t, "Request", edge.Meta[basetypes.MetaReceiverType])
		}
		seen[basetypes.ToNodeFromID(edge.From).Name+":"+target.Name] = true
	}
	require.Equal(t, map[string]bool{"run:R": true, "run:Get": true, "configured:R": true, "configured:Get": true}, seen)
}

// TestGoChainShadowedClient prevents a shadowed local from replacing the outer dependency chain's evidence.
func TestGoChainShadowedClient(t *testing.T) {
	src := []byte(`package p
import "github.com/go-resty/resty/v2"
import "net/http"
func shadow(url string) {
 client := resty.New()
 { client := &http.Client{}; response, _ := client.Get(url); _ = response.Body }
 response, _ := client.R().Get(url)
 _ = response.Body()
}
`)
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("shadow.go", src, nil)
	require.NoError(t, err)
	packages := map[int]string{}
	receivers := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "Get" {
			packages[edge.Line], _ = edge.Meta[basetypes.MetaImportPath].(string)
			receivers[edge.Line], _ = edge.Meta[basetypes.MetaReceiverType].(string)
		}
	}
	// The qualified literal retains its package despite a shadowed short Client name.
	require.Equal(t, map[int]string{6: "net/http", 7: "github.com/go-resty/resty/v2"}, packages)
	require.Equal(t, map[int]string{6: "Client", 7: "Request"}, receivers)
}
