package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinSpringFieldInjectionOwner checks the consumer and dependency token.
func TestKotlinSpringFieldInjectionOwner(t *testing.T) {
	const source = `@Service
class Api {
    @Autowired lateinit var repo: Repo
}`
	result, err := NewKotlinExtractor().Extract("Api.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name == "Api" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing Api type")
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeConsumes && edge.From == owner && edge.Meta[basetypes.MetaDIToken] == "Repo" {
			return
		}
	}
	t.Fatal("missing Api consumes Repo injection fact")
}
