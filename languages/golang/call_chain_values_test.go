package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoBaseCommandReceivers distinguishes named and nested command objects in normal indexing.
func TestGoBaseCommandReceivers(t *testing.T) {
	src := []byte(`package p
import "os/exec"
func run(x, y string) {
 a := exec.Command("a", x); b := exec.Command("b", y)
 _, _ = a.Output(); _, _ = b.Output()
 _, _ = exec.Command("c", x).Output(); _, _ = exec.Command("d", y).Output()
}
`)
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			extractor := NewGoExtractor()
			if full {
				extractor = NewGoExtractorWithOptions(pipeline.FullValueFlowOptions())
			}
			result, err := extractor.Extract("commands.go", src, nil)
			require.NoError(t, err)
			bindings := make(map[string]bool)
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.From).Name == "Command" {
					bindings[edge.To] = true
				}
				callee, _ := edge.Meta[basetypes.MetaCalleeTarget].(string)
				if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(callee).Name == "Command" {
					bindings[edge.To] = true
				}
			}
			seen := make(map[string]bool)
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "Output" {
					continue
				}
				values := basetypes.CallReceiverValues(edge.Meta)
				require.Len(t, values, 1)
				require.True(t, bindings[values[0]], "receiver must refer to its actual Command result")
				require.False(t, seen[values[0]], "distinct command objects must not share receiver identity")
				seen[values[0]] = true
			}
			require.Len(t, seen, 4)
		})
	}
}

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
