package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCallFactMetadata retains caller identity without sharing mutable argument metadata.
func TestCallFactMetadata(t *testing.T) {
	fact := CallFact{Caller: "owner", Callee: "callee"}
	input := map[string]any{MetaCandidate: true}
	argument := fact.ArgumentMetadata(CallArgumentFact{Position: 2, Meta: input})
	require.Equal(t, map[string]any{MetaCandidate: true, MetaCallerCallable: "owner", MetaCalleeTarget: "callee", MetaArgIndex: 2}, argument)
	argument[MetaCandidate] = false
	require.Equal(t, true, input[MetaCandidate])
	require.Equal(t, map[string]any{MetaCallerCallable: "owner", MetaCalleeTarget: "callee", MetaReturnsToCall: true, MetaReturnPosition: 0}, fact.ResultMetadata(CallResultFact{}))
	require.Equal(t, 3, fact.ResultMetadata(CallResultFact{Position: 3, Meta: map[string]any{MetaReturnPosition: 1}})[MetaReturnPosition])
	require.Empty(t, (CallFact{}).ResultMetadata(CallResultFact{}))
}
