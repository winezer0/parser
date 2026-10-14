package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonReceiverLookupWithoutFactIndex checks method metadata fallback.
func TestPythonReceiverLookupWithoutFactIndex(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "first", Meta: map[string]any{basetypes.MetaReceiver: "Service"}},
		{ID: "second", Meta: map[string]any{}},
	}}
	cases := []struct{ id, want string }{{"first", "Service"}, {"second", ""}, {"missing", ""}}
	for _, tc := range cases {
		if got := pyCallerReceiverType(tc.id, result); got != tc.want {
			t.Errorf("field receiver %s=%q, want %q", tc.id, got, tc.want)
		}
	}
}
