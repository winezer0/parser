package basetypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReceiverContentReferences preserves independent receiver evidence through persistence and rewrites.
func TestReceiverContentReferences(t *testing.T) {
	for _, test := range []struct {
		name string
		meta map[string]any
		want []string
	}{
		{"direct_receiver", map[string]any{MetaCallReceiverValues: []string{"object"}}, []string{"object"}},
		{"frozen_content", map[string]any{MetaCallReceiverValues: []string{"object"}, MetaCallReceiverContentValues: []string{"object", "read"}}, []string{"object", "read"}},
		{"empty_content", map[string]any{MetaCallReceiverValues: []string{"object"}, MetaCallReceiverContentValues: []string{}}, nil},
		{"invalid_content", map[string]any{MetaCallReceiverValues: []string{"object"}, MetaCallReceiverContentValues: []any{1, "", "read"}}, []string{"read"}},
		{"invalid_type", map[string]any{MetaCallReceiverValues: []string{"object"}, MetaCallReceiverContentValues: "read"}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			wire, err := json.Marshal(test.meta)
			require.NoError(t, err)
			var restored map[string]any
			require.NoError(t, json.Unmarshal(wire, &restored))
			for _, meta := range []map[string]any{test.meta, restored} {
				require.Equal(t, []string{"object"}, CallReceiverValues(meta))
				require.Equal(t, test.want, CallReceiverContentValues(meta))
				fact := DataflowFactFromEdge(&Edge{Meta: meta})
				cloned := CloneDataflowFact(fact)
				if len(fact.CallReceiverContentValues) > 0 {
					fact.CallReceiverContentValues[0] = "changed"
				}
				edge := cloned.ToEdge("owner")
				require.Equal(t, test.want, CallReceiverContentValues(edge.Meta))
				_, emitted := meta[MetaCallReceiverContentValues]
				_, kept := edge.Meta[MetaCallReceiverContentValues]
				require.Equal(t, emitted, kept)
			}
		})
	}
	meta := map[string]any{MetaCallReceiverValues: []string{"object"}, MetaCallReceiverContentValues: []any{"object", "read"}}
	values := CallReceiverContentValues(meta)
	values[0] = "changed"
	RewriteValueBindingReferences(meta, func(id string) string { return "scoped:" + id })
	require.Equal(t, []string{"scoped:object"}, CallReceiverValues(meta))
	require.Equal(t, []string{"scoped:object", "scoped:read"}, CallReceiverContentValues(meta))
}

// TestReceiverContentSnapshot isolates mutable source facts and preserves explicit empty content.
func TestReceiverContentSnapshot(t *testing.T) {
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	site := CallFact{Caller: "owner", Callee: "callee", CallLine: 1, CallCol: 2}
	builder.AddCall(site)
	site.ReceiverContentValues = []string{}
	builder.AddCall(site)
	require.NotNil(t, builder.Snapshot().Calls()[0].ReceiverContentValues)
	site.ReceiverContentValues = []string{"read"}
	builder.AddCall(site)
	frozen := builder.Snapshot()
	builder.Calls[0].ReceiverContentValues[0] = "mutated"
	require.Equal(t, []string{"read"}, frozen.Calls()[0].ReceiverContentValues)
	returned := frozen.Calls()
	returned[0].ReceiverContentValues[0] = "mutated again"
	require.Equal(t, []string{"read"}, frozen.Calls()[0].ReceiverContentValues)
}
