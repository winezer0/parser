package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSNestControllerPrefixesStopAtClassBoundary checks adjacent controllers.
func TestTSNestControllerPrefixesStopAtClassBoundary(t *testing.T) {
	src := []byte(`@Controller('alpha')
class Alpha { @Get('one') one() {} }
@Controller('beta')
class Beta { @Get('two') two() {} }
class Plain { @Get('three') three() {} }
import { Controller, Get } from '@nestjs/common';`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if path, ok := node.Meta[basetypes.MetaPath].(string); ok {
				paths[path] = true
			}
		}
	}
	if !paths["/alpha/one"] || !paths["/beta/two"] || paths["/beta/three"] || paths["/alpha/two"] {
		t.Fatalf("route paths=%v", paths)
	}
}
