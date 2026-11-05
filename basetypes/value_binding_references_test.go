package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRewriteValueBindingReferences preserves non-reference metadata and missing identities.
func TestRewriteValueBindingReferences(t *testing.T) {
	meta := map[string]any{MetaMemoryLocation: "object", MetaCallerCallable: "owner", MetaValueBindingTarget: "local", MetaFieldPath: "field", MetaCallReceiverValues: []any{"receiver"}}
	RewriteValueBindingReferences(meta, func(id string) string { return "scoped:" + id })
	require.Equal(t, map[string]any{MetaMemoryLocation: "scoped:object", MetaCallerCallable: "scoped:owner", MetaValueBindingTarget: "scoped:local", MetaFieldPath: "field", MetaCallReceiverValues: []string{"scoped:receiver"}}, meta)
	RewriteValueBindingReferences(nil, nil)
	RewriteValueBindingReferences(meta, nil)
	RewriteValueBindingReferences(map[string]any{MetaMemoryLocation: 1, MetaCallerCallable: ""}, func(id string) string { t.Fatal("invalid reference rewrite"); return id })
}
