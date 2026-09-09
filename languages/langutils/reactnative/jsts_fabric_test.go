package reactnative

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestEmitFabricComponentNodes_Basic(t *testing.T) {
	src := []byte(`import { codegenNativeComponent } from 'react-native';
import type { ViewProps } from 'react-native';

interface NativeProps extends ViewProps {
  onChange?: DirectEventHandler<ChangeEvent>;
}

export default codegenNativeComponent<NativeProps>('RCTMyView');
`)
	result := &basetypes.ExtractionResult{}
	fileID := "MyViewNativeComponent.ts"
	node := &basetypes.Node{
		ID: fileID, Kind: basetypes.KindFile, Name: fileID,
		FilePath: fileID, Language: "typescript",
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: fileID, FileID: fileID, Language: "typescript", Result: result})
	EmitFabricComponentNodes(src, em)

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "RCTMyView" {
			found = true
			if n.Meta == nil || n.Meta[basetypes.MetaFabricComponent] != "RCTMyView" {
				t.Fatal("expected fabric_component meta")
			}
			events, ok := n.Meta[basetypes.MetaFabricEvents].([]string)
			if !ok || len(events) != 1 || events[0] != "onChange" {
				t.Fatalf("expected [onChange] fabric events, got %v", n.Meta[basetypes.MetaFabricEvents])
			}
			break
		}
	}
	if !found {
		t.Fatal("expected fabric component node 'RCTMyView'")
	}
}

func TestEmitFabricComponentNodes_NoMatch(t *testing.T) {
	src := []byte(`const x = 42;`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "test.ts", FileID: "test.ts", Language: "typescript", Result: result})
	EmitFabricComponentNodes(src, em)

	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta[basetypes.MetaFabricComponent] != nil {
			t.Fatal("expected no fabric component")
		}
	}
}
