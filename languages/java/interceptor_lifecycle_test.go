package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestSpringInterceptorLifecycle verifies registration facts require an imported typed registry.
func TestSpringInterceptorLifecycle(t *testing.T) {
	const source = `import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
class Config {
  public void addInterceptors(InterceptorRegistry registry) { registry.addInterceptor(new Auth()); }
}`
	result, err := NewJavaExtractor().Extract("Config.java", []byte(source), nil)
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
	require.Equal(t, []string{"new Auth()"}, expressions)
}
