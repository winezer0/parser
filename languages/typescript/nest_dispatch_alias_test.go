package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestNestJS_DispatchImportAlias requires a NestJS named import for an aliased decorator.
func TestNestJS_DispatchImportAlias(t *testing.T) {
	for _, tc := range []struct {
		path string
		want int
	}{{"@nestjs/common", 1}, {"./other", 0}} {
		src := []byte("import { UseGuards as Guards } from '" + tc.path + "';\nclass Controller {\n  @Guards(AuthGuard)\n  handle() {}\n}")
		result, err := NewTypeScriptExtractor().Extract("nest-dispatch-alias.ts", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDispatchDecorator] == "UseGuards" && edge.Meta[basetypes.MetaReceiverType] == "AuthGuard" {
				count++
			}
		}
		if count != tc.want {
			t.Fatalf("%s dispatch edges = %d, want %d", tc.path, count, tc.want)
		}
	}
}

// TestNestJSDispatchRequiresVisibleImport rejects an unrelated same-name decorator.
func TestNestJSDispatchRequiresVisibleImport(t *testing.T) {
	src := []byte(`function UseGuards(_guard: unknown) { return (_target: unknown) => {}; }
class Controller {
  @UseGuards(AuthGuard)
  handle() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("local-dispatch.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDispatchDecorator] == "UseGuards" {
			t.Fatalf("local decorator produced NestJS dispatch: %#v", edge)
		}
	}
}

// TestNestJSDispatchShadowedImport rejects a block-local decorator binding.
func TestNestJSDispatchShadowedImport(t *testing.T) {
	src := []byte(`import { UseGuards } from '@nestjs/common';
{
  const UseGuards = (_guard: unknown) => (_target: unknown) => {};
  class Controller {
    @UseGuards(AuthGuard)
    handle() {}
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-dispatch.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDispatchDecorator] == "UseGuards" {
			t.Fatalf("shadowed decorator produced NestJS dispatch: %#v", edge)
		}
	}
}
