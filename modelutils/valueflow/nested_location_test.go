package valueflow

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestNestedLocationKeys keeps typed keys independent inside the same field path.
func TestNestedLocationKeys(t *testing.T) {
	state := New()
	base := Location{ObjectID: "object", OwnerID: "owner", Field: "nested.items", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: "a"}}
	state.Write(base, []Value{{ID: "taint"}}, false)
	for _, test := range []struct {
		name string
		key  basetypes.ValueKey
		want []Value
	}{
		{"same", base.Key, []Value{{ID: "taint"}}},
		{"distinct", basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: "b"}, nil},
		{"typed", basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "a"}, nil},
		{"unknown", basetypes.ValueKey{Kind: basetypes.ValueKeyUnknown}, []Value{{ID: "taint", Candidate: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			location := base
			location.Key = test.key
			got := state.Read(location)
			if len(test.want) == 0 {
				require.Empty(t, got)
				return
			}
			require.Equal(t, test.want, got)
		})
	}
	meta := (basetypes.ValueBinding{ObjectID: base.ObjectID, OwnerID: base.OwnerID, Field: base.Field, Key: base.Key}).Metadata()
	require.Equal(t, "nested.items", meta[basetypes.MetaFieldPath])
	require.Equal(t, base.Key.Identity(), meta[basetypes.MetaContainerKey])
}
