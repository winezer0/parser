package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinSpringRoutePathEvidence checks named literal and dynamic path arguments.
func TestKotlinSpringRoutePathEvidence(t *testing.T) {
	const source = `@RestController
class Api {
 @GetMapping(path = "/users")
 fun users(): String = "ok"
 @PostMapping(DYNAMIC_PATH)
 fun dynamic(): String = "ok"
}`
	result, err := NewKotlinExtractor().Extract("Api.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	contracts := map[string]bool{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
			contract, _ := node.Meta[basetypes.MetaContractID].(string)
			contracts[contract] = true
		}
	}
	if len(contracts) != 1 || !contracts["http::GET::/users"] {
		t.Fatalf("spring contracts = %#v", contracts)
	}
}

// TestKotlinSpringMappingVariants checks the HTTP contract for each static mapping.
func TestKotlinSpringMappingVariants(t *testing.T) {
	const source = `@RestController
class Api {
 @GetMapping("/get") fun get(): String = "ok"
 @PostMapping(value = "/post") fun post(): String = "ok"
 @PutMapping(path = "/put") fun put(): String = "ok"
 @DeleteMapping("/delete") fun delete(): String = "ok"
 @PatchMapping("/patch") fun patch(): String = "ok"
 @RequestMapping("/any") fun any(): String = "ok"
 @GetMapping(path = DYNAMIC) fun unknown(): String = "ok"
 @RequestMapping(path = "/explicit", method = RequestMethod.POST) fun explicit(): String = "ok"
 @RequestMapping(path = "/unknown-method", method = DYNAMIC_METHOD) fun unknownMethod(): String = "ok"
}`
	result, err := NewKotlinExtractor().Extract("Api.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"http::GET::/get": true, "http::POST::/post": true,
		"http::PUT::/put": true, "http::DELETE::/delete": true,
		"http::PATCH::/patch": true, "http::ANY::/any": true,
		"http::POST::/explicit": true,
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSpring {
			continue
		}
		contract, _ := node.Meta[basetypes.MetaContractID].(string)
		if !want[contract] {
			t.Fatalf("unexpected contract %q", contract)
		}
		delete(want, contract)
	}
	if len(want) != 0 {
		t.Fatalf("missing contracts %#v", want)
	}
}

// TestKotlinSpringMultipleRequestMethods keeps each static method as a separate contract.
func TestKotlinSpringMultipleRequestMethods(t *testing.T) {
	const source = `@RestController
class Api {
 @RequestMapping(path = "/items", method = [RequestMethod.GET, RequestMethod.POST])
 fun items(): String = "ok"
 @RequestMapping(path = "/dynamic", method = [RequestMethod.GET, DYNAMIC_METHOD])
 fun dynamic(): String = "ok"
}`
	result, err := NewKotlinExtractor().Extract("Api.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"http::GET::/items": true, "http::POST::/items": true}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSpring {
			continue
		}
		contract, _ := node.Meta[basetypes.MetaContractID].(string)
		if !want[contract] {
			t.Fatalf("unexpected route contract %q", contract)
		}
		delete(want, contract)
	}
	if len(want) != 0 {
		t.Fatalf("missing route contracts %#v", want)
	}
}
