package basetypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCallArgumentLiteralEvidence rejects missing, malformed and nonpositive positions.
func TestCallArgumentLiteralEvidence(t *testing.T) {
	for _, sample := range []struct {
		name     string
		value    any
		position int
		want     bool
	}{
		{"typed", []string{"1", "3"}, 3, true},
		{"JSON", []any{"1", "3"}, 1, true},
		{"other", []string{"1"}, 2, false},
		{"zero", []string{"0"}, 0, false},
		{"negative", []string{"-1"}, -1, false},
		{"missing", nil, 1, false},
		{"scalar", "1", 1, false},
		{"numeric", []any{float64(1)}, 1, false},
		{"noncanonical", []string{"01"}, 1, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			meta := map[string]any{MetaCallLiteralArguments: sample.value}
			require.Equal(t, sample.want, CallArgumentIsLiteral(meta, sample.position))
			encoded, err := json.Marshal(meta)
			require.NoError(t, err)
			var restored map[string]any
			require.NoError(t, json.Unmarshal(encoded, &restored))
			require.Equal(t, sample.want, CallArgumentIsLiteral(restored, sample.position))
		})
	}
}

// TestNamedNilRequiresPackageProof prevents parser-local absence from proving a package builtin.
func TestNamedNilRequiresPackageProof(t *testing.T) {
	meta := map[string]any{MetaCallNilArguments: []string{"1"}}
	require.False(t, CallArgumentIsLiteral(meta, 1))
	meta[MetaCallNilBuiltinProven] = true
	require.True(t, CallArgumentIsLiteral(meta, 1))
	encoded, err := json.Marshal(meta)
	require.NoError(t, err)
	var restored map[string]any
	require.NoError(t, json.Unmarshal(encoded, &restored))
	require.True(t, CallArgumentIsLiteral(restored, 1))
	require.False(t, CallArgumentIsLiteral(restored, 2))
	restored[MetaCallNilBuiltinProven] = "true"
	require.False(t, CallArgumentIsLiteral(restored, 1))
}
