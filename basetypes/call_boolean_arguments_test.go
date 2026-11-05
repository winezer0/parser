package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallArgumentBoolean(t *testing.T) {
	for _, sample := range []struct {
		name        string
		value       any
		position    int
		want, known bool
	}{
		{"true", []string{"2:true"}, 2, true, true},
		{"false", []string{"2:false"}, 2, false, true},
		{"persisted", []any{"1:true", "2:false"}, 2, false, true},
		{"missing", []string{"1:true"}, 2, false, false},
		{"unknown position", []string{"0:true"}, 0, false, false},
		{"duplicate", []string{"2:true", "2:true"}, 2, false, false},
		{"contradiction", []string{"2:true", "2:false"}, 2, false, false},
		{"malformed", []string{"2:maybe", "2:true"}, 2, false, false},
		{"non-string", []any{"2:true", 4}, 2, false, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			got, known := CallArgumentBoolean(map[string]any{MetaCallBooleanArguments: sample.value}, sample.position)
			require.Equal(t, sample.known, known)
			require.Equal(t, sample.want, got)
		})
	}
}
