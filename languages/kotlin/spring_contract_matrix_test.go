package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinSpringRouteMethodMatrix keeps route contracts distinct across annotations.
func TestKotlinSpringRouteMethodMatrix(t *testing.T) {
	const source = `@RestController
class Api {
 @PutMapping("/put") fun put(): String = "ok"
 @DeleteMapping(path = "/delete") fun delete(): String = "ok"
 @PatchMapping(value = "/patch") fun patch(): String = "ok"
 @RequestMapping("/any") fun any(): String = "ok"
 @RequestMapping(path = "/trace", method = RequestMethod.TRACE) fun trace(): String = "ok"
 @RequestMapping(path = "/dynamic", method = DYNAMIC) fun dynamic(): String = "ok"
 @RequestMapping(path = "/mixed", method = [RequestMethod.GET, DYNAMIC]) fun mixed(): String = "ok"
}`
	want := map[string]bool{
		"http::PUT::/put": false, "http::DELETE::/delete": false,
		"http::PATCH::/patch": false, "http::ANY::/any": false,
		"http::TRACE::/trace": false,
	}
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewKotlinExtractorWithOptions(opts).Extract("Api.kt", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int{}
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
				id, _ := node.Meta[basetypes.MetaContractID].(string)
				got[id]++
			}
		}
		if len(got) != len(want) {
			t.Fatalf("route contracts = %#v", got)
		}
		for id := range want {
			if got[id] != 1 {
				t.Fatalf("route %s count = %d; all=%#v", id, got[id], got)
			}
		}
	}
}
