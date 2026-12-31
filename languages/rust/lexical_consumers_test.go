package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustLexicalCallIdentity keeps local closures, sibling shadows, and items distinct.
func TestRustLexicalCallIdentity(t *testing.T) {
	source := `struct A {} struct B {} impl A { fn hit(&self){} } impl B { fn hit(&self){} }
fn target() {} fn run(x:A) { target(); { let x:B=B{}; x.hit(); } x.hit(); let target=||{}; target(); }`
	result, err := NewRustExtractor().Extract("identity.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := make(map[string]string)
	var target, closure string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			methods[node.TypeName] = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "target" {
			target = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closure = node.ID
		}
	}
	want := []string{target, methods["B"], methods["A"], closure}
	var actual []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			actual = append(actual, edge.To)
		}
	}
	if len(actual) != len(want) {
		t.Fatalf("calls=%v want=%v", actual, want)
	}
	for i := range want {
		if actual[i] != want[i] || want[i] == "" {
			t.Fatalf("calls=%v want=%v", actual, want)
		}
	}
}

// TestRustClosureOwnershipAndCaptures verifies exact nested owners and selected parameter targets.
func TestRustClosureOwnershipAndCaptures(t *testing.T) {
	source := `fn sink(v:i32){} fn run(input:i32){ let a=move || sink(input); let b=|own:i32| || sink(own); }`
	result, err := NewRustExtractor().Extract("capture.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := make(map[string]bool)
	params := make(map[string]string)
	captured := make(map[string]bool)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.ID] = true
		}
		if node.Kind == basetypes.KindParam {
			params[node.ID] = node.Name
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && !closures[edge.From] {
			t.Fatalf("nested call owned by nonclosure: %+v", edge)
		}
		if edge.Kind == basetypes.EdgeCaptures {
			if !closures[edge.From] {
				t.Fatalf("capture owner=%s", edge.From)
			}
			captured[params[edge.To]] = true
		}
	}
	if !captured["input"] || !captured["own"] || len(captured) != 2 {
		t.Fatalf("captures=%v params=%v", captured, params)
	}
}

// TestRustFlowUsesSelectedDeclarations rejects undeclared assignment targets and retains call identity.
func TestRustFlowUsesSelectedDeclarations(t *testing.T) {
	source := `struct A {} impl A { fn hit(&self,input:i32)->i32{input} } fn run(client:A,input:i32)->i32 { let value=input; { let value=0; consume(value); } missing=value; client.hit(value) }`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("flow_identity.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var call *basetypes.Edge
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "missing" {
			t.Fatalf("invented local: %+v", node)
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaLexicalName] == "client" {
			call = edge
		}
	}
	if call == nil {
		t.Fatal("missing client call")
	}
	argument, resultCount := false, 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == call.Line && edge.SourceCol == call.SourceCol {
			if edge.Meta[basetypes.MetaArgIndex] != 2 {
				t.Fatalf("argument position=%v", edge.Meta)
			}
			argument = true
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaReturnsToCall] == true {
			if edge.From != call.To || edge.SourceCol != call.SourceCol || edge.Meta[basetypes.MetaCallerCallable] != call.From {
				t.Fatalf("result identity=%+v call=%+v", edge, call)
			}
			resultCount++
		}
	}
	if !argument || resultCount != 1 {
		t.Fatalf("argument=%v results=%d", argument, resultCount)
	}
}

// TestRustUnknownDispatchCannotSelectSameSpelledMembers exercises generic and duplicate source types.
func TestRustUnknownDispatchCannotSelectSameSpelledMembers(t *testing.T) {
	for _, source := range []string{
		`struct T {} impl T { fn hit(&self){} } fn run<T>(input:T){ input.hit(); }`,
		`mod a { pub struct T {pub value:i32} } mod b { pub struct T {pub value:bool} } fn run(input:T){ input.hit(); }`,
	} {
		result, err := NewRustExtractor().Extract("unknown.rs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && (result.EdgeTargetIdentity(edge).IsResolved || edge.Meta[basetypes.MetaReceiverType] != nil) {
				t.Fatalf("unknown source dispatch resolved: %+v", edge)
			}
		}
	}
}
