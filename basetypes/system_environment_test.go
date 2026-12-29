package basetypes

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

// TestSystemAvailabilityRequiresExplicitEvidence covers numeric boundaries and unknown target facts.
func TestSystemAvailabilityRequiresExplicitEvidence(t *testing.T) {
	for _, tc := range []struct {
		version, platform string
		want              bool
	}{
		{"3.9", "windows", true}, {"3.10", "linux", true}, {"3.9.0", "linux", true},
		{"3.8", "linux", false}, {"4", "linux", false}, {"", "linux", false},
		{"3.10", "", false}, {"3.10", "darwin", false}, {"3.x", "linux", false},
	} {
		a := CallableAvailability{Since: "3.9", Before: "4", Platforms: []string{"windows", "linux"}}
		require.Equal(t, tc.want, a.Allows(SystemEnvironment{Version: tc.version, Platform: tc.platform}), "%+v", tc)
	}
	require.True(t, (CallableAvailability{}).Allows(SystemEnvironment{}))
	for _, version := range []string{"v3.9", "3..9", "3.9-beta", ">=3.9", "-1", "1.2.3.4.5", "4294967296"} {
		require.Error(t, (SystemEnvironment{Version: version}).Validate())
		require.Error(t, (CallableAvailability{Since: version}).Validate())
	}
	for _, a := range []CallableAvailability{
		{Since: "4", Before: "3"}, {Since: "3.9", Before: "3.9.0"},
		{Platforms: []string{"Linux"}}, {Platforms: []string{""}}, {Platforms: []string{"linux", "linux"}},
	} {
		require.Error(t, a.Validate())
		require.False(t, a.Allows(SystemEnvironment{}))
	}
	require.Error(t, (SystemEnvironment{Platform: "host"}).Validate())
}

// TestSystemEnvironmentContextRoundTrip preserves explicit facts on both nodes and call edges.
func TestSystemEnvironmentContextRoundTrip(t *testing.T) {
	env := SystemEnvironment{Version: "3.10", Platform: "linux"}
	pc := &ParserContext{Module: &ModuleContext{SystemEnvironment: env}}
	node, edge := &Node{}, &Edge{}
	ApplyParserContextToNode(node, pc)
	ApplyParserContextToEdge(edge, pc)
	for _, meta := range []map[string]any{node.Meta, edge.Meta} {
		wire, err := json.Marshal(meta)
		require.NoError(t, err)
		var restored map[string]any
		require.NoError(t, json.Unmarshal(wire, &restored))
		require.Equal(t, env, SystemEnvironmentFromMeta(restored))
	}
	require.Equal(t, SystemEnvironment{}, SystemEnvironmentFromMeta(nil))
}
