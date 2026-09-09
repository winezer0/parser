package reactnative

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/tsemitter"
)

func TestMineRNNativeEmitsObjC(t *testing.T) {
	src := []byte(`- (void)sendEventWithName:(NSString *)name body:(id)body {
    [self sendEventWithName:@"onProgress" body:@{@"pct": @(pct)}];
}`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "RCTModule.m", Kind: basetypes.KindFile,
		Name: "RCTModule.m", FilePath: "RCTModule.m",
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "RCTModule.m", FileID: "RCTModule.m", Language: "objc", Result: result})
	nodeAuto20 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: "sendEventWithName:body:", StartLine: 1, StartCol: 0, EndLine: 3, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto20)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto20.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: 1}))

	funcRanges := references.BuildFuncRanges(result)
	callerFor := func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }
	MineRNNativeEmitsObjC(src, callerFor, em)

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeListensOn && e.Meta[basetypes.MetaTransport] == RNNativeEventTransport {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeListensOn for RN native event")
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Name == "onProgress" {
			if node.StartLine != 2 || node.EndLine != 2 {
				t.Fatalf("RN event location = %d-%d, want 2-2", node.StartLine, node.EndLine)
			}
			return
		}
	}
	t.Fatal("expected RN native event node")
}

func TestMineRNNativeEmitsSwift(t *testing.T) {
	src := []byte(`func startObserving() {
    sendEvent(withName: "onData", body: ["key": value])
}`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "RCTModule.swift", Kind: basetypes.KindFile,
		Name: "RCTModule.swift", FilePath: "RCTModule.swift",
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "RCTModule.swift", FileID: "RCTModule.swift", Language: "swift", Result: result})
	nodeAuto49 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "startObserving", StartLine: 1, StartCol: 0, EndLine: 3, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto49)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto49.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: 1}))

	funcRanges := references.BuildFuncRanges(result)
	callerFor := func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }
	MineRNNativeEmitsSwift(src, callerFor, em)

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeListensOn && e.Meta[basetypes.MetaTransport] == RNNativeEventTransport {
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
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "test.m", FileID: "test.m", Language: "objc", Result: result})
	MineRNNativeEmitsObjC(src, nil, em)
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
	node := &basetypes.Node{
		ID: fileID, Kind: basetypes.KindFile,
		Name: fileID, FilePath: fileID,
	}
	result.AddNode(node)
	seen := make(map[string]bool)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: fileID, FileID: fileID, Language: "swift", Result: result})
	EmitExpoModuleNodes(src, em, seen)

	var found bool
	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta[basetypes.MetaExpoModule] == "MyExpoModule" && n.Meta[basetypes.MetaExpoMethod] == "doSomething" {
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
	node := &basetypes.Node{
		ID: fileID, Kind: basetypes.KindFile,
		Name: fileID, FilePath: fileID,
	}
	result.AddNode(node)
	seen := make(map[string]bool)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: fileID, FileID: fileID, Language: "swift", Result: result})
	EmitExpoModuleNodes(src, em, seen)

	var count int
	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta[basetypes.MetaExpoModule] == "Test" && n.Meta[basetypes.MetaExpoMethod] == "foo" {
			count++
		}
	}
	if count > 1 {
		t.Fatalf("expected deduplicated Expo node, got %d", count)
	}
}
