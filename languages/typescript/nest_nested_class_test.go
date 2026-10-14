package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSNestedClassDispatchBelongsOnlyToInnerMethod checks decorator ownership.
func TestTSNestedClassDispatchBelongsOnlyToInnerMethod(t *testing.T) {
	src := []byte(`import { UseGuards } from '@nestjs/common';
class AuthGuard {}
class Outer {
  build() {
    class Inner {
      @UseGuards(AuthGuard)
      handle() {}
    }
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-nest-class.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDispatchDecorator] != "UseGuards" {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From)
		if owner.TypeName != "Inner" || owner.Name != "handle" || edge.Line != 6 {
			t.Fatalf("nested decorator assigned to wrong method: owner=%+v edge=%+v", owner, edge)
		}
		found = true
	}
	if !found {
		t.Fatal("missing nested class dispatch")
	}
}

// TestTSNestedDynamicModuleProviderBelongsOnlyToInnerClass checks provider ownership.
func TestTSNestedDynamicModuleProviderBelongsOnlyToInnerClass(t *testing.T) {
	src := []byte(`class Service {}
class Outer {
  build() {
    class Inner {
      static forRoot() {
        return {providers: [{provide: 'TOKEN', useClass: Service}]};
      }
    }
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-provider.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeProvides || edge.Meta[basetypes.MetaProvidesFor] != "TOKEN" {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From)
		if owner.Name != "Inner" || edge.Line != 6 {
			t.Fatalf("nested provider assigned to wrong class: owner=%+v edge=%+v", owner, edge)
		}
		found = true
	}
	if !found {
		t.Fatal("missing inner-class provider")
	}
}
