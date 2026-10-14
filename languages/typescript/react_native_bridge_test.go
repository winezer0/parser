package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSReactNativeCallsKeepModuleIdentity checks native bridge boundaries.
func TestTSReactNativeCallsKeepModuleIdentity(t *testing.T) {
	src := []byte(`import { NativeModules } from 'react-native';
const camera = NativeModules.CameraBridge;
function run(value: string) {
  camera.capture(value);
  NativeModules.CameraBridge.close();
}`)
	result, err := NewTypeScriptExtractor().Extract("rn_bridge.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"capture": 4, "close": 5}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaRNModule] != "CameraBridge" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if line, ok := want[target.Name]; ok {
			if edge.Line != line || edge.Meta[basetypes.MetaBridge] != "rn" || target.TypeName != "CameraBridge" {
				t.Errorf("native call = %#v", edge)
			}
			delete(want, target.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing native calls: %v", want)
	}
}
