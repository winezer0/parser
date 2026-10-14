package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSHapiObjectOverridesKeepOnlyConfirmedRoute checks shared object field resolution.
func TestTSHapiObjectOverridesKeepOnlyConfirmedRoute(t *testing.T) {
	src := []byte(`import Hapi from '@hapi/hapi';
const server = Hapi.server();
declare const options: {path: string; method: 'GET'};
function handler() {}
server.route({path: '/overridden', method: 'GET', ...options, handler});
server.route({...options, path: '/confirmed', method: 'POST', handler});`)
	result, err := NewTypeScriptExtractor().Extract("hapi-overrides.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkHapi || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		count++
		if node.Meta[basetypes.MetaPath] != "/confirmed" || node.Meta[basetypes.MetaHTTPMethod] != "POST" {
			t.Fatalf("unconfirmed Hapi route: %#v", node.Meta)
		}
	}
	if count != 1 {
		t.Fatalf("confirmed Hapi routes = %d, want 1", count)
	}
}
