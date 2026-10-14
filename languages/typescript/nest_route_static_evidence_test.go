package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNestRoutesNeedStaticDecoratorPaths checks method and controller path evidence.
func TestTSNestRoutesNeedStaticDecoratorPaths(t *testing.T) {
	src := []byte(`declare const path: string;
@Controller('/api')
class Good {
  @Get(path) dynamic() {}
  @Get('/bad\x41') escaped() {}
  @Get('/ok') valid() {}
}

@Controller(path)
class Unknown {
  @Get('/inside') inside() {}
}

import { Controller, Get } from '@nestjs/common';`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("nest-static-path.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkNestJS || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				if node.Meta[basetypes.MetaPath] != "/api/ok" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
					t.Fatalf("unverified Nest route: %#v", node.Meta)
				}
				count++
			}
			if count != 1 {
				t.Fatalf("confirmed Nest routes=%d, want 1", count)
			}
		})
	}
}

// TestTSNestEmptyLiteralPathMeansRoot keeps an explicitly empty route literal.
func TestTSNestEmptyLiteralPathMeansRoot(t *testing.T) {
	src := []byte("@Controller() class Root { @Get('') index() {} }\nimport { Controller, Get } from '@nestjs/common';")
	result, err := NewTypeScriptExtractor().Extract("nest-root.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaPath] == "/" && node.Meta[basetypes.MetaHTTPMethod] == "GET" {
			return
		}
	}
	t.Fatal("missing root NestJS route")
}
