package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNestEscapedTokenNeedsDecodedEvidence checks provider and injection tokens.
func TestTSNestEscapedTokenNeedsDecodedEvidence(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
class Service {}
class Module {
  static forRoot() { return {providers: [
    {provide: 'WRONG\x41', useClass: Service},
    {provide: 'PLAIN', useClass: Service},
  ]}; }
}
class Consumer {
  constructor(@Inject('WRONG\x41') private bad: Service,
              @Inject('PLAIN') private good: Service) {}
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("nest-escaped-token.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			provided, consumed := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeProvides {
					if edge.Meta[basetypes.MetaProvidesFor] == "PLAIN" {
						provided++
					} else if edge.Meta[basetypes.MetaProvidesFor] != nil {
						t.Fatalf("unverified provider token: %#v", edge.Meta)
					}
				}
				if edge.Kind == basetypes.EdgeConsumes {
					if edge.Meta[basetypes.MetaDIToken] == "PLAIN" {
						consumed++
					} else if edge.Meta[basetypes.MetaDIToken] != nil {
						t.Fatalf("unverified injection token: %#v", edge.Meta)
					}
				}
			}
			if provided != 1 || consumed != 1 {
				t.Fatalf("provided=%d consumed=%d, want one PLAIN each", provided, consumed)
			}
		})
	}
}
