package tsemitter_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoNestedCallsKeepExactSourceSpans exercises real call-expression captures through NodeEmitter.
func TestGoNestedCallsKeepExactSourceSpans(t *testing.T) {
	const source = "package demo\nimport \"os/exec\"\nfunc run(cmd string) {\n\t_, _ = exec.Command(\"sh\", \"-c\", cmd).CombinedOutput()\n}\n"
	const inner = "exec.Command(\"sh\", \"-c\", cmd)"
	const outer = inner + ".CombinedOutput()"
	result, err := golang.NewGoExtractor().Extract("nested.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(source, outer)
	want := map[uint32]map[string]any{}
	for _, text := range []string{inner, outer} {
		want[uint32(start+len(text))] = map[string]any{
			"Type": "call_expression", "StartByte": uint32(start), "EndByte": uint32(start + len(text)),
			"StartLine": 4, "StartCol": 9, "EndLine": 4, "EndCol": 9 + len(text),
		}
	}
	seen := make(map[uint32]bool)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.SourceFile != "nested.go" || edge.Line != 4 || edge.SourceCol != 9 {
			continue
		}
		span, ok := edge.Meta[basetypes.MetaCallSourceSpan].(map[string]any)
		if !ok {
			t.Fatalf("real nested call lost its source span: %#v", edge.Meta)
		}
		end, ok := span["EndByte"].(uint32)
		if !ok || !reflect.DeepEqual(span, want[end]) || seen[end] {
			t.Fatalf("unexpected nested call span: got=%#v want=%#v seen=%t", span, want[end], seen[end])
		}
		seen[end] = true
		if fact, valid := basetypes.CallSourceSpanFromMeta(edge.Meta); !valid || fact.StartByte != uint32(start) || fact.EndByte != end || fact.Text != "" {
			t.Fatalf("real call span did not round-trip through the shared getter: %#v", fact)
		}
		probe := &basetypes.Edge{Kind: basetypes.EdgeCalls, SourceFile: edge.SourceFile, Line: edge.Line, SourceCol: edge.SourceCol}
		basetypes.EnsureCallSiteIdentity(probe)
		if edge.Meta[basetypes.MetaCallSiteID] != probe.Meta[basetypes.MetaCallSiteID] {
			t.Fatal("source-span emission changed the existing CallSiteID")
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("nested source spans = %#v, want both exact ends %#v", seen, want)
	}
}

// TestInvocationBindingsInheritOnlyUniqueCallOccurrences aligns materialized bindings without guessing across nested calls.
func TestInvocationBindingsInheritOnlyUniqueCallOccurrences(t *testing.T) {
	const owner = "owner"
	const site = "site"
	targetA := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "first", IsResolved: true}).InitToNodeID()
	targetB := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "second", IsResolved: true}).InitToNodeID()
	call := func(target, occurrence string) *basetypes.Edge {
		return &basetypes.Edge{From: owner, To: target, Kind: basetypes.EdgeCalls, SourceFile: "main.js", Line: 4, SourceCol: 8,
			Meta: map[string]any{basetypes.MetaCallSiteID: site, basetypes.MetaOccurrenceID: occurrence}}
	}
	newEmitter := func(calls ...*basetypes.Edge) *tsemitter.NodeEmitter {
		result := &basetypes.ExtractionResult{Edges: calls}
		return tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.js", Language: basetypes.LanguageJavaScript, Result: result})
	}
	newBinding := func(kind basetypes.EdgeKind, target string) *basetypes.Edge {
		emitter := newEmitter()
		from, to := "input", basetypes.ToNodeFromID(target)
		calleeMetadata := (basetypes.ToNode{Name: basetypes.ToNodeFromID(target).Name}).InitToNodeID()
		if kind == basetypes.EdgeReturnsTo {
			from, to = target, basetypes.ToNode{Name: "output", NodeKind: basetypes.KindLocal, IsResolved: true}
		}
		binding := emitter.Edge(tsemitter.EdgeSpec{From: from, To: to, Kind: kind, Line: 4, SourceCol: 8,
			Meta: map[string]any{basetypes.MetaCallerCallable: owner, basetypes.MetaCalleeTarget: calleeMetadata, basetypes.MetaCallSiteID: site}})
		emitter.Result.AddEdge(binding)
		// Some language handlers materialize bindings before call edges. Normalize only
		// after both are present so result order does not affect invocation identity.
		emitter.Result.AddEdge(call(targetB, site+"\x00span:10:20"))
		emitter.NormalizeInvocationBindingOccurrences()
		return binding
	}

	for _, kind := range []basetypes.EdgeKind{basetypes.EdgeArgOf, basetypes.EdgeReturnsTo} {
		t.Run(string(kind), func(t *testing.T) {
			binding := newBinding(kind, targetB)
			if got := binding.Meta[basetypes.MetaOccurrenceID]; got != site+"\x00span:10:20" {
				t.Fatalf("binding occurrence = %q, want exact call occurrence", got)
			}
		})
	}

	t.Run("target disambiguates nested calls", func(t *testing.T) {
		emitter := newEmitter(call(targetA, site+"\x00span:1:8"), call(targetB, site+"\x00span:10:20"))
		binding := emitter.Edge(tsemitter.EdgeSpec{From: "input", To: basetypes.ToNodeFromID(targetB), Kind: basetypes.EdgeArgOf, Line: 4, SourceCol: 8,
			Meta: map[string]any{basetypes.MetaCallerCallable: owner, basetypes.MetaCalleeTarget: targetB, basetypes.MetaCallSiteID: site}})
		emitter.Result.AddEdge(binding)
		emitter.NormalizeInvocationBindingOccurrences()
		if got := binding.Meta[basetypes.MetaOccurrenceID]; got != site+"\x00span:10:20" {
			t.Fatalf("disambiguated occurrence = %q", got)
		}
	})

	t.Run("ambiguous same target stays provisional", func(t *testing.T) {
		emitter := newEmitter(call(targetB, site+"\x00span:1:8"), call(targetB, site+"\x00span:10:20"))
		binding := emitter.Edge(tsemitter.EdgeSpec{From: "input", To: basetypes.ToNodeFromID(targetB), Kind: basetypes.EdgeArgOf, Line: 4, SourceCol: 8,
			Meta: map[string]any{basetypes.MetaCallerCallable: owner, basetypes.MetaCalleeTarget: targetB, basetypes.MetaCallSiteID: site}})
		emitter.Result.AddEdge(binding)
		emitter.NormalizeInvocationBindingOccurrences()
		if got := binding.Meta[basetypes.MetaOccurrenceID]; got != site+"\x00occurrence:0" {
			t.Fatalf("ambiguous occurrence = %q, want provisional identity", got)
		}
	})
}
