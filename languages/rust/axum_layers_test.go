package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestAxumLayersFollowRouteChain checks layers attach only to routes already inside their receiver.
func TestAxumLayersFollowRouteChain(t *testing.T) {
	const source = `use axum::Router;
fn auth() {}
fn handler() {}
fn setup() { let app = Router::new().route("/one", axum::routing::get(handler)).route_layer(auth).route("/two", axum::routing::get(handler)); }
`
	result, err := NewRustExtractor().Extract("app.rs", []byte(source), nil)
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
	require.Equal(t, map[string][]string{"/one": {"auth"}, "/two": {}}, found)
}
