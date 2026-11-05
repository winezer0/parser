package valueflow

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestDecimalIndex checks canonical numeric identity without interpreting foreign literal syntax.
func TestDecimalIndex(t *testing.T) {
	for _, tc := range []struct{ token, value string }{
		{"0", "0"}, {"001", "1"}, {"-1", "-1"}, {"+2", "2"}, {"9223372036854775807", "9223372036854775807"},
		{"", ""}, {"0x10", ""}, {"1_0", ""}, {"1.0", ""}, {"index", ""}, {"9223372036854775808", ""},
	} {
		t.Run(tc.token, func(t *testing.T) {
			want := basetypes.ValueKey{}
			if tc.value != "" {
				want = basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: tc.value}
			}
			require.Equal(t, want, DecimalIndex(tc.token))
		})
	}
}

// TestIntegerIndex checks radix identity and conservative handling of unsupported literal forms.
func TestIntegerIndex(t *testing.T) {
	for _, tc := range []struct{ token, value string }{
		{"0", "0"}, {"010", "8"}, {"0x10", "16"}, {"0b10", "2"}, {"10", "10"},
		{"08", ""}, {"1.0", ""}, {"1e3", ""}, {"1U", ""}, {"0xffffffffffffffff", ""},
	} {
		t.Run(tc.token, func(t *testing.T) {
			want := basetypes.ValueKey{}
			if tc.value != "" {
				want = basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: tc.value}
			}
			require.Equal(t, want, IntegerIndex(tc.token, 0))
		})
	}
	require.Equal(t, basetypes.ValueKey{}, IntegerIndex("1", 1))
}
