package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestKotlinSpringSameLineMethodRoutesKeepOwners(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.GetMapping
class Routes { @GetMapping("/first") fun first() {} @GetMapping("/second") fun second() {} }
`
	result, err := NewKotlinExtractor().Extract("Routes.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, routes := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
			routes[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["first"] || got["/second"] != owners["second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}
