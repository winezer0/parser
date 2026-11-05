package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestTypeScriptDataflow_ParamFlowsToLocal(t *testing.T) {
	src := []byte(`function handler(input: string) {
  const value = input;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) == 0 {
		t.Fatal("expected value_flow edges")
	}

	found := false
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing param input -> local value flow")
	}
}

func TestTypeScriptDataflow_DirectReturnUsesValueFlow(t *testing.T) {
	result, err := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("test.ts", []byte(`function identity(value: string): string {
  return value;
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && basetypes.ToNodeFromID(edge.To).Name == "identity" {
			return
		}
	}
	t.Fatal("expected direct return value_flow to identity")
}

func TestTypeScriptDataflow_ChainedAssignments(t *testing.T) {
	src := []byte(`function pipeline(input: string) {
  let a = input;
  let b = a;
  let c = b;
  return c;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) < 3 {
		t.Fatalf("expected at least 3 value_flow edges, got %d", len(flows))
	}

	var hasInputToA, hasAToB, hasBToC bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[a]::[") {
			hasInputToA = true
		}
		if strings.Contains(from, "::[a]::[") && strings.Contains(to, "::[b]::[") {
			hasAToB = true
		}
		if strings.Contains(from, "::[b]::[") && strings.Contains(to, "::[c]::[") {
			hasBToC = true
		}
	}
	if !hasInputToA || !hasAToB || !hasBToC {
		t.Fatalf("missing chained flows: input->a=%v a->b=%v b->c=%v", hasInputToA, hasAToB, hasBToC)
	}
}

func TestTypeScriptDataflow_AugmentedAssignmentFlowsToLocal(t *testing.T) {
	src := []byte(`function update(input: string, suffix: string) {
  let name = input;
  name += suffix;
  return name;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToName, hasNameToName, hasSuffixToName bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[input]::[") && strings.Contains(to, "::[name]::[") {
			hasInputToName = true
		}
		if strings.Contains(from, "::[name]::[") && strings.Contains(to, "::[name]::[") {
			hasNameToName = true
		}
		if strings.Contains(from, "::[suffix]::[") && strings.Contains(to, "::[name]::[") {
			hasSuffixToName = true
		}
	}
	if !hasInputToName || !hasNameToName || !hasSuffixToName {
		t.Fatalf("missing augmented flows: input->name=%v name->name=%v suffix->name=%v", hasInputToName, hasNameToName, hasSuffixToName)
	}
}

func TestTypeScriptDataflow_AwaitExpressionFlowsToLocal(t *testing.T) {
	src := []byte(`async function source(input: string): Promise<string> {
  return input;
}

async function driver(input: string) {
  const value = await source(input);
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasCallToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[function]::[source]") && strings.Contains(edge.To, "::[value]::[") {
			hasCallToValue = true
			break
		}
	}
	if hasCallToValue {
		t.Fatal("await call result must not bypass returns_to with callable value_flow")
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(edge.To, "::[value]::[") {
			if callee, ok := edge.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(callee, "source") {
				hasReturnsTo = true
				break
			}
		}
	}
	if !hasReturnsTo {
		t.Fatal("missing returns_to for value = await source()")
	}
}

func TestTypeScriptDataflow_AsExpressionFlowsToLocal(t *testing.T) {
	src := []byte(`function cast(input: string | null) {
  const value = input as string;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing input as string -> local value flow")
	}
}

func TestTypeScriptDataflow_TypeAssertionFlowsToLocal(t *testing.T) {
	src := []byte(`function cast(input: string | null) {
  const value = <string>input;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing <string>input -> local value flow")
	}
}

func TestTypeScriptDataflow_NonNullExpressionFlowsToLocal(t *testing.T) {
	src := []byte(`function unwrap(input?: string) {
  const value = input!;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing input! -> local value flow")
	}
}

func TestTypeScriptDataflow_SatisfiesExpressionFlowsToLocal(t *testing.T) {
	src := []byte(`function keep(input: string) {
  const value = input satisfies string;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing input satisfies string -> local value flow")
	}
}

func TestTypeScriptDataflow_InstantiationExpressionCallFlowsToLocal(t *testing.T) {
	src := []byte(`function source<T>(input: T): T {
  return input;
}

function driver(input: string) {
  const value = source<string>(input);
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasCallToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[function]::[source]") && strings.Contains(edge.To, "::[value]::[") {
			hasCallToValue = true
			break
		}
	}
	if !hasCallToValue {
		t.Fatal("missing source<string>() -> local returns_to")
	}
}

func TestTypeScriptDataflow_AsExpressionCallReturnsTo(t *testing.T) {
	src := []byte(`function source(): string { return "ok"; }

function driver() {
  const value = source() as string;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(edge.To, "::[value]::[") {
			if callee, ok := edge.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(callee, "source") {
				hasReturnsTo = true
				break
			}
		}
	}
	if !hasReturnsTo {
		t.Fatal("missing returns_to for value = source() as string")
	}
}

func TestTypeScriptDataflow_TypeAssertionCallReturnsTo(t *testing.T) {
	src := []byte(`function source(): string { return "ok"; }

function driver() {
  const value = <string>source();
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(edge.To, "::[value]::[") {
			if callee, ok := edge.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(callee, "source") {
				hasReturnsTo = true
				break
			}
		}
	}
	if !hasReturnsTo {
		t.Fatal("missing returns_to for value = <string>source()")
	}
}

func TestTypeScriptDataflow_InstantiationExpressionCallReturnsTo(t *testing.T) {
	src := []byte(`function source<T>(): T { throw new Error("x"); }

function driver() {
  const value = source<string>();
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(edge.To, "::[value]::[") {
			if callee, ok := edge.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(callee, "source") {
				hasReturnsTo = true
				break
			}
		}
	}
	if !hasReturnsTo {
		t.Fatal("missing returns_to for value = source<string>()")
	}
}

func TestTypeScriptDataflow_PromiseAndChainedMemberReturnsTo(t *testing.T) {
	src := []byte(`interface User { value: number; load(): Promise<number>; }
async function source(): Promise<User> { return {} as User; }
async function driver() {
  const first = await source();
  const second = await source().value;
  return await source().load();
}`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("promise-chain.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindLocal {
			locals[node.Name] = node.ID
		}
	}
	for _, name := range []string{"first", "second"} {
		if locals[name] == "" {
			t.Fatalf("expected local %s", name)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeReturnsTo || edge.To != locals[name] {
				continue
			}
			if basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindFunction {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing returns_to for await/chained value %s", name)
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.To).Name == "driver" {
			if strings.Contains(basetypes.ToNodeFromID(edge.From).Name, "load") && edge.Meta[basetypes.MetaReturnsToCall] == true && edge.SourceCol > 0 {
				return
			}
		}
	}
	t.Fatal("missing returns_to for chained async call returned by driver")
}

func TestTypeScriptDataflow_ReturnCallMemberPreservesCallee(t *testing.T) {
	src := []byte(`function source(): { value: string } { return { value: "ok" }; }

function driver() {
  return source().value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo) {
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if from.Name == "source" && from.NodeKind == basetypes.KindFunction && to.Name == "driver" {
			return
		}
	}
	t.Fatal("expected returns_to from source to driver for return source().value")
}

func TestTypeScriptDataflow_TernaryExpressionFlowsBothBranchesToLocal(t *testing.T) {
	src := []byte(`function choose(flag: boolean, left: string, right: string) {
  const value = flag ? left : right;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing ternary flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_ConditionalTryCatchReturnsTo(t *testing.T) {
	src := []byte(`async function sourceA(input: string): Promise<string> { return input; }
async function sourceB(input: string): Promise<string> { return input; }
async function sourceC(input: string): Promise<string> { return input; }
async function driver(flag: boolean, input: string): Promise<string> {
  let value: string;
  try {
    value = await sourceA(input);
  } catch (err) {
    value = sourceB(input);
  }
  return flag ? value : await sourceC(value);
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("branch-flow.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	localValue := tsFindNode(result, basetypes.KindLocal, "value")
	if localValue == nil {
		t.Fatal("expected local value")
	}
	want := map[string]bool{"sourceA": false, "sourceB": false, "sourceC": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if _, ok := want[from.Name]; !ok {
			continue
		}
		if from.Name == "sourceC" && to.Name != "driver" {
			continue
		}
		if (from.Name == "sourceA" || from.Name == "sourceB") && to.Name != "value" {
			continue
		}
		want[from.Name] = true
	}
	for name, found := range want {
		if !found {
			t.Errorf("missing returns_to from %s; edges=%#v", name, result.Edges)
		}
	}
}
