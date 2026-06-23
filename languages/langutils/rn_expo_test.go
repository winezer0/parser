package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestMineRNNativeEmitsObjC(t *testing.T) {
	src := []byte(`- (void)sendEventWithName:(NSString *)name body:(id)body {
    [self sendEventWithName:@"onProgress" body:@{@"pct": @(pct)}];
}`)
	result := &basetypes.ExtractionResult{}
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString("RCTModule.m"), Kind: basetypes.KindFile,
		Name: "RCTModule.m", FilePath: "RCTModule.m",
	})
	em := basetypes.NewNodeEmitter("RCTModule.m", "RCTModule.m", "objc", result)
	em.AddNodeAndDefines(basetypes.KindMethod, "sendEventWithName:body:", 1, 3, nil, nil)

	funcRanges := BuildFuncRanges(result)
	callerFor := func(line int) string { return FindEnclosingFunc(funcRanges, line) }
	MineRNNativeEmitsObjC(src, callerFor, "RCTModule.m", result)

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeListensOn && e.Meta["transport"] == RNNativeEventTransport {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeListensOn for RN native event")
	}
}

func TestMineRNNativeEmitsSwift(t *testing.T) {
	src := []byte(`func startObserving() {
    sendEvent(withName: "onData", body: ["key": value])
}`)
	result := &basetypes.ExtractionResult{}
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString("RCTModule.swift"), Kind: basetypes.KindFile,
		Name: "RCTModule.swift", FilePath: "RCTModule.swift",
	})
	em := basetypes.NewNodeEmitter("RCTModule.swift", "RCTModule.swift", "swift", result)
	em.AddNodeAndDefines(basetypes.KindFunction, "startObserving", 1, 3, nil, nil)

	funcRanges := BuildFuncRanges(result)
	callerFor := func(line int) string { return FindEnclosingFunc(funcRanges, line) }
	MineRNNativeEmitsSwift(src, callerFor, "RCTModule.swift", result)

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeListensOn && e.Meta["transport"] == RNNativeEventTransport {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeListensOn for RN Swift native event")
	}
}

func TestMineRNNativeEmits_NoMatch(t *testing.T) {
	src := []byte(`func noop() {}`)
	result := &basetypes.ExtractionResult{}
	MineRNNativeEmitsObjC(src, nil, "test.m", result)
	if len(result.Edges) != 0 {
		t.Fatal("expected no edges for non-RN file")
	}
}

func TestExtractExpoModules_Basic(t *testing.T) {
	src := []byte(`class MyModule: Module {
    func definition() -> ModuleDefinition {
        Name("MyExpoModule")
        Function("doSomething") { (args) in
            // ...
        }
        AsyncFunction("fetchData") { (args) in
            // ...
        }
    }
}`)
	exports := ExtractExpoModules(src)
	if len(exports) != 2 {
		t.Fatalf("expected 2 exports, got %d", len(exports))
	}
	if exports[0].Module != "MyExpoModule" || exports[0].Method != "doSomething" || exports[0].Async {
		t.Fatalf("unexpected first export: module=%s method=%s async=%v", exports[0].Module, exports[0].Method, exports[0].Async)
	}
	if exports[1].Module != "MyExpoModule" || exports[1].Method != "fetchData" || !exports[1].Async {
		t.Fatalf("unexpected second export: module=%s method=%s async=%v", exports[1].Module, exports[1].Method, exports[1].Async)
	}
}

func TestExtractExpoModules_NoModuleDef(t *testing.T) {
	src := []byte(`func helper() {}`)
	exports := ExtractExpoModules(src)
	if exports != nil {
		t.Fatal("expected nil for non-Expo file")
	}
}

func TestEmitExpoModuleNodes(t *testing.T) {
	src := []byte(`class MyModule: Module {
    func definition() -> ModuleDefinition {
        Name("MyExpoModule")
        Function("doSomething") { (args) in }
    }
}`)
	result := &basetypes.ExtractionResult{}
	fileID := "MyModule.swift"
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(fileID), Kind: basetypes.KindFile,
		Name: fileID, FilePath: fileID,
	})
	seen := make(map[string]bool)
	EmitExpoModuleNodes(src, fileID, "swift", fileID, result, seen)

	var found bool
	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta["expo_module"] == "MyExpoModule" && n.Meta["expo_method"] == "doSomething" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Expo module method node 'doSomething'")
	}
}

func TestEmitExpoModuleNodes_Dedup(t *testing.T) {
	src := []byte(`class M: Module {
    func definition() -> ModuleDefinition {
        Name("Test")
        Function("foo") { (args) in }
        Function("foo") { (args) in }
    }
}`)
	result := &basetypes.ExtractionResult{}
	fileID := "Test.swift"
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(fileID), Kind: basetypes.KindFile,
		Name: fileID, FilePath: fileID,
	})
	seen := make(map[string]bool)
	EmitExpoModuleNodes(src, fileID, "swift", fileID, result, seen)

	var count int
	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta["expo_module"] == "Test" && n.Meta["expo_method"] == "foo" {
			count++
		}
	}
	if count > 1 {
		t.Fatalf("expected deduplicated Expo node, got %d", count)
	}
}
