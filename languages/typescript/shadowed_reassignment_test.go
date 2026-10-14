package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSShadowedReassignmentKeepsOuterReceiver checks binding identity across blocks.
func TestTSShadowedReassignmentKeepsOuterReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  { let item: Beta = new Beta(); item = new Beta(); item.run(); }
  item.run();
}`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("shadowed-reassignment.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			innerFound := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && edge.Meta[basetypes.MetaReceiver] == "item" {
					innerFound = true
				}
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
					found = true
					if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
						t.Fatalf("outer receiver lost its type: %v", edge.Meta)
					}
				}
			}
			if !found {
				t.Fatal("missing outer receiver call")
			}
			if !innerFound {
				t.Fatal("missing inner receiver call")
			}
		})
	}
}

// TestTSBlockVarAssignmentDemotesFunctionReceiver checks function-scoped var writes.
func TestTSBlockVarAssignmentDemotesFunctionReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(flag: boolean) {
  if (flag) { var item: Alpha = new Alpha(); item = new Beta() as any; }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("block-var-reassignment.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("function-scoped var assignment kept stale type: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSControlScopeWritesDoNotDemoteOuterReceiver checks catch and loop bindings.
func TestTSControlScopeWritesDoNotDemoteOuterReceiver(t *testing.T) {
	for _, tc := range []struct {
		name, body string
	}{
		{"catch", "try { throw new Beta(); } catch (item) { item = new Beta(); item.run(); }"},
		{"for", "for (let item of [new Beta()]) { item = new Beta(); item.run(); }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("class Alpha { run(): void {} }\nclass Beta { run(): void {} }\nfunction use() {\n let item: Alpha = new Alpha();\n " + tc.body + "\n item.run();\n}")
			result, err := NewTypeScriptExtractor().Extract("control-scope.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
					if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
						t.Fatalf("control-scope write demoted outer receiver: %v", edge.Meta)
					}
					return
				}
			}
			t.Fatal("missing outer receiver call")
		})
	}
}
