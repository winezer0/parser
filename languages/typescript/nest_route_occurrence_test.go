package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNestSameContractKeepsDistinctHandlers checks separate HTTP route occurrences.
func TestTSNestSameContractKeepsDistinctHandlers(t *testing.T) {
	src := []byte(`import { Controller, Get } from '@nestjs/common';
@Controller('/api')
class FirstController {
  @Get('/items') first() {}
}

@Controller('/api')
class SecondController {
  @Get('/items') second() {}
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("nest-occurrences.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			handlers := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkNestJS || node.Meta[basetypes.MetaPath] != "/api/items" {
					continue
				}
				if names, ok := node.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(names) == 1 {
					handlers[names[0]] = true
				}
			}
			if !handlers["first"] || !handlers["second"] || len(handlers) != 2 {
				t.Fatalf("same-contract HTTP handlers=%v", handlers)
			}
		})
	}
}

// TestTSLocalHTTPDecoratorsDoNotClaimNestRoutes checks provider identity.
func TestTSLocalHTTPDecoratorsDoNotClaimNestRoutes(t *testing.T) {
	src := []byte(`function Controller(_path: string): ClassDecorator { return () => {}; }
function Get(_path: string): MethodDecorator { return () => {}; }
@Controller('/fake')
class LocalController {
  @Get('/items') handle() {}
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("local-http.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					t.Fatalf("local decorator claimed NestJS HTTP route: %#v", node)
				}
			}
		})
	}
}

// TestTSAliasedNestHTTPDecoratorsKeepRoute checks visible named import aliases.
func TestTSAliasedNestHTTPDecoratorsKeepRoute(t *testing.T) {
	src := []byte(`import { Controller as Ctrl, Get as Fetch } from '@nestjs/common';
@Ctrl('/api')
class AliasController {
  @Fetch('/items') handle() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if node.Meta[basetypes.MetaPath] != "/api/items" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
				t.Fatalf("aliased Nest route=%#v", node)
			}
			return
		}
	}
	t.Fatal("missing aliased NestJS HTTP route")
}
