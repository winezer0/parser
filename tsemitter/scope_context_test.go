package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestScopeIDOptionalWorkspace accepts module-only contexts without inventing a scope.
func TestScopeIDOptionalWorkspace(t *testing.T) {
	for _, tc := range []struct {
		name    string
		context *basetypes.ParserContext
		want    string
	}{
		{"no context", nil, ""},
		{"module only", &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleName: "demo"}}, ""},
		{"workspace", &basetypes.ParserContext{Workspace: &basetypes.WorkspaceContext{ScopeID: "scope"}}, "scope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			em := NewNodeEmitter(NodeEmitterConfig{Context: tc.context})
			if got := em.ScopeID(); got != tc.want {
				t.Fatalf("scope=%q, want %q", got, tc.want)
			}
		})
	}
}
