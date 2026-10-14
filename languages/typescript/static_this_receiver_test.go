package typescript

import (
	"strconv"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSStaticAndInstanceThisKeepSeparateFieldTypes checks class-side receiver evidence.
func TestTSStaticAndInstanceThisKeepSeparateFieldTypes(t *testing.T) {
	src := []byte(`class InstanceService { run(): void {} }
class StaticService { run(): void {} }
class Holder {
  instance: InstanceService;
  static shared: StaticService;
  static staticCall(): void { this.shared.run(); this.instance.run(); }
  instanceCall(): void { this.instance.run(); this.shared.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("static-this.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"6:this.shared":   "StaticService",
		"6:this.instance": "",
		"7:this.instance": "InstanceService",
		"7:this.shared":   "",
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		receiver, _ := edge.Meta[basetypes.MetaReceiver].(string)
		key := strconv.Itoa(edge.Line) + ":" + receiver
		expected, ok := want[key]
		if !ok {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != expected && !(expected == "" && edge.Meta[basetypes.MetaReceiverType] == nil) {
			t.Fatalf("%s receiver type = %v, want %q", key, edge.Meta[basetypes.MetaReceiverType], expected)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing calls: %v", want)
	}
}
