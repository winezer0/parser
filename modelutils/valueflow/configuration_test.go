package valueflow

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestConfiguredLimits validates defaults, partial overrides and independent snapshots.
func TestConfiguredLimits(t *testing.T) {
	defaults, err := NormalizeLimits(Limits{})
	require.NoError(t, err)
	require.Equal(t, DefaultLimits(), defaults)
	configured, err := NormalizeLimits(Limits{MaxValues: 1})
	require.NoError(t, err)
	require.Equal(t, 1, configured.MaxValues)
	state, err := NewBounded(configured)
	require.NoError(t, err)
	location := Location{ObjectID: "object", OwnerID: "owner", Field: "field"}
	state.Write(location, []Value{{ID: "original"}}, false)
	cloned := state.Clone()
	cloned.Write(location, []Value{{ID: "changed"}}, false)
	require.Equal(t, []Value{{ID: "original"}}, state.Read(location))
	require.Equal(t, []Value{{ID: "changed"}}, cloned.Read(location))
	for _, limits := range []Limits{{MaxValues: -1}, {MaxStates: -1}, {MaxLocations: -1}, {MaxPathDepth: -1}} {
		_, err := NormalizeLimits(limits)
		require.EqualError(t, err, invalidLimitsMessage)
	}
}
