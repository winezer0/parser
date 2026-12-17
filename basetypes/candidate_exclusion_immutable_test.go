package basetypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFrozenCandidateExclusionsOwnershipAndWire(t *testing.T) {
	values := []CandidateExclusion{
		{CandidateID: " beta ", Reason: "conflict", Evidence: EvidenceTypeInference},
		{CandidateID: "alpha", Reason: "conflict"},
		{CandidateID: "beta", Reason: "conflict", Evidence: EvidenceHeuristic},
	}
	normalized, err := NormalizeCandidateExclusions(values)
	require.NoError(t, err)
	frozen, err := FreezeCandidateExclusions(values)
	require.NoError(t, err)
	require.True(t, IsFrozenCandidateExclusions(frozen))
	require.False(t, IsFrozenCandidateExclusions(values))
	values[0].CandidateID = "changed input"
	decoded, err := DecodeCandidateExclusions(frozen)
	require.NoError(t, err)
	require.Equal(t, normalized, decoded)
	decoded[0].CandidateID = "changed output"
	again, err := DecodeCandidateExclusions(frozen)
	require.NoError(t, err)
	require.Equal(t, normalized, again)
	frozenWire, err := json.Marshal(frozen)
	require.NoError(t, err)
	existingWire, err := json.Marshal(normalized)
	require.NoError(t, err)
	require.Equal(t, existingWire, frozenWire)
	var generic any
	require.NoError(t, json.Unmarshal(frozenWire, &generic))
	reopened, err := DecodeCandidateExclusions(generic)
	require.NoError(t, err)
	require.Equal(t, normalized, reopened)
	empty, err := FreezeCandidateExclusions(nil)
	require.NoError(t, err)
	require.Nil(t, empty)
	invalid, err := FreezeCandidateExclusions([]CandidateExclusion{{CandidateID: "alpha"}})
	require.Error(t, err)
	require.Nil(t, invalid)
}
