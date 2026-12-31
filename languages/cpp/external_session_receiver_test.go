package cpp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppQualifiedExternalSessionReceiver retains the declared namespace on the actual method call.
func TestCppQualifiedExternalSessionReceiver(t *testing.T) {
	for _, declaration := range []string{"cpr::Session session;", "cpr::Session session{};"} {
		t.Run(declaration, func(t *testing.T) {
			const source = `#include <cpr/cpr.h>
void run() {
    DECLARATION
    session.Get();
}`
			result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("session.cpp", []byte(strings.Replace(source, "DECLARATION", declaration, 1)), nil)
			require.NoError(t, err)
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).SymbolName() == "Get" {
					require.Equal(t, "cpr::Session", edge.Meta[basetypes.MetaReceiverType], "%+v", edge.Meta)
					return
				}
			}
			t.Fatal("session method call missing")
		})
	}
}

// TestCppUninitializedExternalPointerDoesNotProveReceiver rejects an uninitialized indirect value.
func TestCppUninitializedExternalPointerDoesNotProveReceiver(t *testing.T) {
	const source = `#include <cpr/cpr.h>
void run() {
    cpr::Session *session;
    session->Get();
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("session.cpp", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).SymbolName() == "Get" {
			require.Empty(t, edge.Meta[basetypes.MetaReceiverType])
			return
		}
	}
	t.Fatal("session method call missing")
}

// TestCppOpaqueReceiverState isolates selected objects without treating uninitialized scalars as values.
func TestCppOpaqueReceiverState(t *testing.T) {
	const source = `void run(int input) {
    External first;
    External other;
    int uninitialized;
    first.set(input);
    int output = first.get();
    int isolated = other.get();
    int invalid = uninitialized;
}`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("receiver.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write, read string
	for _, edge := range result.Edges {
		from, to := result.EdgeSourceIdentity(edge), result.EdgeTargetIdentity(edge)
		if edge.Kind == basetypes.EdgeValueFlow && from.Name == "input" && edge.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessWrite {
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, edge.Meta[basetypes.MetaValueAssumption])
			write = edge.To
		}
		if edge.Kind == basetypes.EdgeValueFlow && from.Name == "uninitialized" && to.Name == "invalid" {
			t.Fatal("uninitialized scalar acquired a verified value")
		}
	}
	require.NotEmpty(t, write)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == write && edge.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
			read = edge.To
		}
	}
	require.NotEmpty(t, read)
	var found bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == write && edge.Line == 7 {
			t.Fatal("receiver state crossed into a separate object")
		}
		if edge.Kind == basetypes.EdgeReturnsTo && result.EdgeTargetIdentity(edge).Name == "output" {
			values := basetypes.CallReceiverValues(edge.Meta)
			found = found || len(values) > 0 && values[0] == read
		}
	}
	require.True(t, found)
	require.NotEmpty(t, result.Quality.Diagnostics)
}
