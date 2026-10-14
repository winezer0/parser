package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustSameLineFunctionsKeepFieldOwners checks source position ownership.
func TestRustSameLineFunctionsKeepFieldOwners(t *testing.T) {
	const source = `struct Alpha { value: i32 }
struct Beta { value: i32 }
fn first() -> i32 { let item: Alpha = todo!(); item.value } fn second() -> i32 { let item: Beta = todo!(); item.value }
`
	result, err := NewRustExtractor().Extract("same-line-owner.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["first"] == "" || owners["second"] == "" {
		t.Fatalf("missing functions: %v", owners)
	}
	reads := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			reads["Alpha"] = edge.From == owners["first"]
		}
		if edge.Meta[basetypes.MetaReceiverType] == "Beta" {
			reads["Beta"] = edge.From == owners["second"]
		}
	}
	if !reads["Alpha"] || !reads["Beta"] {
		t.Fatalf("Rust same-line reads=%v", reads)
	}
}

// TestRustSameLineFunctionsKeepCallOwners checks typed method calls per function.
func TestRustSameLineFunctionsKeepCallOwners(t *testing.T) {
	const source = `struct Alpha; struct Beta;
impl Alpha { fn ping(&self) {} } impl Beta { fn ping(&self) {} }
fn first() { let item: Alpha = Alpha; item.ping(); } fn second() { let item: Beta = Beta; item.ping(); }
`
	result, err := NewRustExtractor().Extract("same-line-calls.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, targets := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "ping" && (node.TypeName == "Alpha" || node.TypeName == "Beta") {
			targets[node.TypeName] = node.ID
		}
	}
	if len(owners) != 2 || len(targets) != 2 {
		t.Fatalf("owners=%v targets=%v", owners, targets)
	}
	calls := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 3 {
			continue
		}
		if edge.From == owners["first"] && edge.To == targets["Alpha"] {
			calls["first"] = true
		}
		if edge.From == owners["second"] && edge.To == targets["Beta"] {
			calls["second"] = true
		}
	}
	if !calls["first"] || !calls["second"] {
		t.Fatalf("Rust same-line calls=%v", calls)
	}
}

// TestRustSameLineFunctionsKeepEventOwners checks tracing and channel event ownership.
func TestRustSameLineFunctionsKeepEventOwners(t *testing.T) {
	const source = `fn first() { info!("first"); tx_a.send(1); } fn second() { info!("second"); tx_b.send(2); }
`
	result, err := NewRustExtractor().Extract("same-line-events.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["first"] == "" || owners["second"] == "" {
		t.Fatalf("missing function owners: %v", owners)
	}
	owned := map[string]map[string]bool{"first": {}, "second": {}}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits || edge.Line != 1 {
			continue
		}
		for name, owner := range owners {
			if edge.From != owner {
				continue
			}
			for _, node := range result.Nodes {
				if node.ID != edge.To {
					continue
				}
				if node.Meta[basetypes.MetaMessage] == name {
					owned[name]["tracing"] = true
				}
				if node.Meta[basetypes.MetaChannel] == map[string]string{"first": "tx_a", "second": "tx_b"}[name] {
					owned[name]["channel"] = true
				}
			}
		}
	}
	for _, name := range []string{"first", "second"} {
		if !owned[name]["tracing"] || !owned[name]["channel"] {
			t.Errorf("event owners for %s = %v, want tracing and channel edges", name, owned[name])
		}
	}
}

// TestRustOtherFunctionLocalTypeDoesNotResolveUnknownReceiver keeps absent evidence unresolved.
func TestRustOtherFunctionLocalTypeDoesNotResolveUnknownReceiver(t *testing.T) {
	const source = `struct Alpha { value: i32 }
fn first() { let item: Alpha = todo!(); let _ = item.value; }
fn second() { let item = mystery(); let _ = item.value; item.ping(); }
`
	result, err := NewRustExtractor().Extract("unknown-receiver.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Line == 3 && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeCalls) && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			t.Fatal("unknown receiver inherited a different function's Alpha type")
		}
	}
}

// TestRustBlockShadowStopsAtScopeEnd checks receiver types after nested blocks.
func TestRustBlockShadowStopsAtScopeEnd(t *testing.T) {
	const source = `struct Alpha { value: i32 } struct Beta { value: i32 }
fn run() {
    let item: Alpha = todo!();
    { let item: Beta = todo!(); let _ = item.value; }
    let _ = item.value;
}`
	result, err := NewRustExtractor().Extract("block-shadow.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && (edge.Line == 4 || edge.Line == 5) {
			if recv, ok := edge.Meta[basetypes.MetaReceiverType].(string); ok {
				seen[edge.Line] = recv
			}
		}
	}
	if seen[4] != "Beta" || seen[5] != "Alpha" {
		t.Fatalf("block receiver types=%v", seen)
	}
}
