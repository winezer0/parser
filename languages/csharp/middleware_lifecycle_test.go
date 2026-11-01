package csharp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestAspNetMiddlewareLifecycle verifies typed pipeline registrations retain their source occurrence.
func TestAspNetMiddlewareLifecycle(t *testing.T) {
	const source = `using Microsoft.AspNetCore.Builder;
class Startup {
  void Configure(IApplicationBuilder app) { app.UseMiddleware<Auth>(); app.UseAuthentication(); }
}`
	result, err := NewCSharpExtractor().Extract("Startup.cs", []byte(source), nil)
	require.NoError(t, err)
	var expressions []string
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaRouterOperation] != basetypes.RouterOperationGlobal {
			continue
		}
		participants, ok := basetypes.DecodeRouteParticipants(node.Meta[basetypes.MetaRouteParticipants])
		require.True(t, ok)
		for _, participant := range participants {
			expressions = append(expressions, participant.Expression)
		}
	}
	require.Equal(t, []string{"Auth", "UseAuthentication"}, expressions)
}
