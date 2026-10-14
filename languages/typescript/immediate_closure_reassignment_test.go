package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSImmediateClosureReassignmentDemotesReceiver checks an executed nested write.
func TestTSImmediateClosureReassignmentDemotesReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  (() => { item = new Beta() as any; })();
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("immediate-write.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("executed nested write kept stale type: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSUncalledClosureWriteKeepsReceiver excludes an unexecuted nested write.
func TestTSUncalledClosureWriteKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("uncalled-write.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("uncalled nested write demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSDirectlyCalledClosureWriteDemotesReceiver checks a named local closure call.
func TestTSDirectlyCalledClosureWriteDemotesReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  change();
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("named-closure-write.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("called closure write kept stale receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSConditionallyCalledClosureWriteDemotesReceiver checks a possible nested call.
func TestTSConditionallyCalledClosureWriteDemotesReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  if (flag) { change(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("conditional-closure-write.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("possible closure write kept stale receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSShadowedClosureCallKeepsReceiver checks the callee binding at the call.
func TestTSShadowedClosureCallKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  { const change = () => {}; change(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-closure-call.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("shadowed closure call demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSConditionalClosureWriteAcrossFlowModes keeps receiver evidence independent of value flow.
func TestTSConditionalClosureWriteAcrossFlowModes(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  if (flag) { change(); }
  item.run();
}`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("conditional-closure-modes.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
					if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
						t.Fatalf("flow mode claimed stale receiver: %v", edge.Meta)
					}
					return
				}
			}
			t.Fatal("missing receiver call")
		})
	}
}
