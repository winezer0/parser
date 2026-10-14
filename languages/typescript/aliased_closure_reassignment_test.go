package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSAliasedClosureWriteDemotesReceiver checks immutable local alias invocation.
func TestTSAliasedClosureWriteDemotesReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  const alias = change;
  if (flag) { alias(); }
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
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("aliased-write.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 8 && edge.Meta[basetypes.MetaReceiver] == "item" {
					if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
						t.Fatalf("executed alias kept stale type: %v", edge.Meta)
					}
					return
				}
			}
			t.Fatal("missing outer receiver call")
		})
	}
}

// TestTSUncalledAliasKeepsReceiver excludes an alias that is only declared.
func TestTSUncalledAliasKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  const alias = change;
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("uncalled-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("uncalled alias demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing outer receiver call")
}

// TestTSChainedConstAliasesDemoteReceiver checks a second immutable alias.
func TestTSChainedConstAliasesDemoteReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  const alias = change;
  const second = alias;
  second();
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("chained-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 9 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("chained alias kept stale type: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSShadowedAliasCallKeepsReceiver checks a same-name callee in a nested block.
func TestTSShadowedAliasCallKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  const alias = change;
  { const alias = () => {}; alias(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 8 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("shadowed alias demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSMutableAliasCallTracksCapturedWrite keeps a directly invoked let alias.
func TestTSMutableAliasCallTracksCapturedWrite(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  let alias = change;
  alias();
  item.run();
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("mutable-alias.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 8 && edge.Meta[basetypes.MetaReceiver] == "item" {
					if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
						t.Fatalf("mutable alias kept stale type: %v", edge.Meta)
					}
					return
				}
			}
			t.Fatal("missing receiver call")
		})
	}
}

// TestTSReassignedMutableAliasKeepsReceiver avoids attributing a different callee.
func TestTSReassignedMutableAliasKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  let alias = change;
  alias = () => {};
  alias();
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("reassigned-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 9 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("reassigned alias demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSNestedBlockAliasCallTracksCapturedWrite checks an inner lexical alias.
func TestTSNestedBlockAliasCallTracksCapturedWrite(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  { const alias = change; alias(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("nested alias kept stale type: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}

// TestTSNestedBlockReassignedAliasKeepsReceiver excludes a changed inner alias.
func TestTSNestedBlockReassignedAliasKeepsReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use() {
  let item: Alpha = new Alpha();
  const change = () => { item = new Beta() as any; };
  { let alias = change; alias = () => {}; alias(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-reassigned.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 7 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
				t.Fatalf("changed nested alias demoted receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing receiver call")
}
