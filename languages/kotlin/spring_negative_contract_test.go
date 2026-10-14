package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinSpringAnnotationsNeedValidOwners rejects misplaced framework facts.
func TestKotlinSpringAnnotationsNeedValidOwners(t *testing.T) {
	const source = `@Entity
fun notAnEntity() {}
@Autowired
val outside: Repo = Repo()
@GetMapping("/orphan")
class NotAHandler
@RestController
class Api {
 @GetMapping(DYNAMIC)
 fun dynamic() {}
 @RequestMapping(path = "/unknown", method = RequestMethod.UNKNOWN)
 fun unknown() {}
}`
	result, err := NewKotlinExtractor().Extract("Misplaced.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
			t.Fatalf("misplaced or dynamic annotation produced route: %#v", node.Meta)
		}
		if node.Meta[basetypes.MetaSpringEntity] == true {
			t.Fatalf("function became entity: %#v", node.Meta)
		}
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaInjection] == "field" {
			t.Fatalf("top-level property became injected member: %#v", edge)
		}
	}
}
