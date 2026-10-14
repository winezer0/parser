package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSClassFieldConstructorInitializerTypesMethodCall checks local evidence.
func TestTSClassFieldConstructorInitializerTypesMethodCall(t *testing.T) {
	src := []byte(`class Service { run() {} }
class Controller {
  private service = new Service();
  handle() { this.service.run(); }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("class-initializer.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Method == "run" {
					if edge.Meta[basetypes.MetaReceiverType] != "Service" {
						t.Fatalf("constructor field call receiver=%v, want Service", edge.Meta)
					}
					return
				}
			}
			t.Fatal("missing service.run call")
		})
	}
}

// TestTSClassFieldShadowedConstructorStaysUnconfirmed rejects borrowed type names.
func TestTSClassFieldShadowedConstructorStaysUnconfirmed(t *testing.T) {
	src := []byte(`class Service { run() {} }
function outer(Service: new () => unknown) {
  class Controller {
    private service = new Service();
    handle() { this.service.run(); }
  }
  return Controller;
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-field-constructor.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] == "Service" || edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone {
				t.Fatalf("shadowed constructor confirmed Service receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing shadowed service.run call")
}
