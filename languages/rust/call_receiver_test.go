package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustSimpleReceiverIdentity retains actual local names without inventing identities for compound receivers.
func TestRustSimpleReceiverIdentity(t *testing.T) {
	const source = `fn run(response: Unknown, holder: Holder) {
    response.text();
    holder.response.bytes();
    make().consume();
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewRustExtractorWithOptions(options).Extract("receiver.rs", []byte(source), nil)
		require.NoError(t, err)
		got := map[string]string{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeCalls {
				continue
			}
			receiver, _ := edge.Meta[basetypes.MetaReceiver].(string)
			got[basetypes.ToNodeFromID(edge.To).Name] = receiver
		}
		require.Equal(t, map[string]string{"text": "response", "bytes": "", "consume": "", "make": ""}, got)
	}
}

// TestRustGenericMethodReceiver carries the same actual receiver into call and result facts.
func TestRustGenericMethodReceiver(t *testing.T) {
	const source = `async fn run(response: Response) {
    let output = response.decode::<Value>().await?;
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewRustExtractorWithOptions(options).Extract("generic.rs", []byte(source), nil)
		require.NoError(t, err)
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeReturnsTo || result.EdgeTargetIdentity(edge).Name != "output" {
				continue
			}
			values := basetypes.CallReceiverValues(edge.Meta)
			if edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueCall {
				require.True(t, basetypes.IsCandidateValueEdge(edge))
				require.Empty(t, values)
				continue
			}
			require.Len(t, values, 1)
			require.Equal(t, "response", result.EndpointIdentity(values[0]).Name)
			found = true
		}
		require.True(t, found, "missing generic method result")
	}
}

func TestRustUseTreeSelfDoesNotShadowMethodReceiver(t *testing.T) {
	const source = `use core::error::{self, Request};
struct Error;
impl Error {
    fn run(&self) { self.chain(); }
}`
	result, err := NewRustExtractor().Extract("receiver.rs", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 4 || basetypes.ToNodeFromID(edge.To).Name != "chain" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		require.Equal(t, "Error", target.TypeName)
		require.Equal(t, basetypes.ReceiverEvidenceTyped, edge.Meta[basetypes.MetaReceiverEvidence])
		return
	}
	t.Fatal("missing method receiver call")
}
