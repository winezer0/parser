package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptDataflow_ArrayDestructuringFlowsToLocals(t *testing.T) {
	src := []byte(`function pick(input: string[]) {
  const [first, second] = input;
  return first + second;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToFirst, hasInputToSecond bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[first]::[") {
			hasInputToFirst = true
		}
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[second]::[") {
			hasInputToSecond = true
		}
	}
	if !hasInputToFirst || !hasInputToSecond {
		t.Fatalf("missing array destructuring flows: input->first=%v input->second=%v", hasInputToFirst, hasInputToSecond)
	}
}

func TestTypeScriptDataflow_ObjectDestructuringFlowsToLocals(t *testing.T) {
	src := []byte(`function pick(input: { left: string; right: string }) {
  const { left, right: alias } = input;
  return left + alias;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToLeft, hasInputToAlias bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[left]::[") {
			hasInputToLeft = true
		}
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[alias]::[") {
			hasInputToAlias = true
		}
	}
	if !hasInputToLeft || !hasInputToAlias {
		t.Fatalf("missing object destructuring flows: input->left=%v input->alias=%v", hasInputToLeft, hasInputToAlias)
	}
}

func TestTypeScriptDataflow_DestructuringAssignmentCallReturnsToLocals(t *testing.T) {
	src := []byte(`function source(): [string, string] { return ["a", "b"]; }

function driver() {
  let first: string, second: string;
  [first, second] = source();
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasFirst, hasSecond bool
	for _, edge := range rets {
		to := edge.To
		callee, _ := edge.Meta[basetypes.MetaCalleeTarget].(string)
		if !strings.Contains(callee, "source") {
			continue
		}
		if strings.Contains(to, "::[first]::[") {
			hasFirst = true
		}
		if strings.Contains(to, "::[second]::[") {
			hasSecond = true
		}
	}
	if !hasFirst || !hasSecond {
		t.Fatalf("missing destructuring returns_to: first=%v second=%v", hasFirst, hasSecond)
	}
}

func TestTypeScriptDataflow_ObjectParamDestructuringFlows(t *testing.T) {
	src := []byte(`function useConfig({ name, version }: { name: string; version: string }) {
  let x = name;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var hasParamName bool
	var hasParamVersion bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(n.ID, "::[name]::[") {
			hasParamName = true
		}
		if n.Kind == basetypes.KindParam && strings.Contains(n.ID, "::[version]::[") {
			hasParamVersion = true
		}
	}
	if !hasParamName {
		t.Fatalf("missing param node 'name' from destructured param, nodes: %v", paramNodeIDs(result))
	}
	if !hasParamVersion {
		t.Fatalf("missing param node 'version' from destructured param, nodes: %v", paramNodeIDs(result))
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasParamToLocal bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[name]::[") && strings.Contains(to, "::[x]::[") {
			hasParamToLocal = true
		}
	}
	if !hasParamToLocal {
		t.Fatalf("missing object param destructuring flow: param name -> local x, flows: %v", flowSummary(result))
	}
}

func TestTypeScriptDataflow_ArrayParamDestructuringFlows(t *testing.T) {
	src := []byte(`function pickFirst([first, second]: [string, string]) {
  let a = first;
  let b = second;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var hasParamFirst bool
	var hasParamSecond bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(n.ID, "::[first]::[") {
			hasParamFirst = true
		}
		if n.Kind == basetypes.KindParam && strings.Contains(n.ID, "::[second]::[") {
			hasParamSecond = true
		}
	}
	if !hasParamFirst {
		t.Fatalf("missing param node 'first' from array destructured param, nodes: %v", paramNodeIDs(result))
	}
	if !hasParamSecond {
		t.Fatalf("missing param node 'second' from array destructured param, nodes: %v", paramNodeIDs(result))
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasFirstFlow, hasSecondFlow bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[first]::[") && strings.Contains(to, "::[a]::[") {
			hasFirstFlow = true
		}
		if strings.Contains(from, "::[second]::[") && strings.Contains(to, "::[b]::[") {
			hasSecondFlow = true
		}
	}
	if !hasFirstFlow {
		t.Fatalf("missing array param destructuring flow: param first -> local a, flows: %v", flowSummary(result))
	}
	if !hasSecondFlow {
		t.Fatalf("missing array param destructuring flow: param second -> local b")
	}
}

func TestTypeScriptDataflow_NestedParamDestructuringNodes(t *testing.T) {
	src := []byte(`function process({ data: { value } }: { data: { value: string } }) {
  let x = value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var hasValueParam bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(n.ID, "::[value]::[") {
			hasValueParam = true
		}
	}
	if !hasValueParam {
		t.Fatalf("missing param node 'value' from nested destructured param, nodes: %v", paramNodeIDs(result))
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasFlow bool
	for _, edge := range flows {
		to := edge.To
		if strings.Contains(to, "::[x]::[") {
			hasFlow = true
			break
		}
	}
	if !hasFlow {
		t.Fatalf("missing nested destructuring flow to local x, flows: %v", flowSummary(result))
	}
}

func TestTypeScriptDataflow_CallArgOf(t *testing.T) {
	src := []byte(`function sink(value: string) {}

function driver(input: string) {
  sink(input);
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	args := tsEdgesOfKind(result.Edges, basetypes.EdgeArgOf)
	if len(args) == 0 {
		t.Fatal("expected arg_of edges")
	}

	found := false
	for _, edge := range args {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "[sink]") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing param input -> sink arg_of")
	}
}

func TestTypeScriptDataflow_CallReturnsTo(t *testing.T) {
	src := []byte(`function source(): string { return "ok"; }

function driver() {
  const result = source();
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	if len(rets) == 0 {
		t.Fatal("expected returns_to edges")
	}

	found := false
	for _, edge := range rets {
		if strings.Contains(edge.To, "::[result]::[") {
			if callee, ok := edge.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(callee, "source") {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("missing returns_to for result = source()")
	}
}

func TestTypeScriptDataflow_EmitsLocalAndParamNodes(t *testing.T) {
	src := []byte(`function handler(input: string) {
  const value = input;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var hasParam, hasLocal bool
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			hasParam = true
		}
		if node.Kind == basetypes.KindLocal && node.Name == "value" {
			hasLocal = true
		}
	}
	if !hasParam || !hasLocal {
		t.Fatalf("expected param and local nodes, got param=%v local=%v", hasParam, hasLocal)
	}
}
