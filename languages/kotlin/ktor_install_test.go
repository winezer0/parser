package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestKtorInstallScope verifies a sibling routing branch does not inherit another branch plugin.
func TestKtorInstallScope(t *testing.T) {
	const source = `import io.ktor.server.routing.*
import io.ktor.server.application.*
fun configure() {
  routing {
    route("/one") { install(Auth); get("/first") { } }
    route("/two") { get("/second") { } }
  }
}`
	result, err := NewKotlinExtractor().Extract("app.kt", []byte(source), nil)
	require.NoError(t, err)
	found := map[string][]string{}
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		found[path] = []string{}
		participants, _ := basetypes.DecodeRouteParticipants(node.Meta[basetypes.MetaRouteParticipants])
		for _, participant := range participants {
			if participant.Role == basetypes.RouteParticipantRoleMiddleware {
				found[path] = append(found[path], participant.Expression)
			}
		}
	}
	require.Equal(t, map[string][]string{"/first": {"Auth"}, "/second": {}}, found)
}
