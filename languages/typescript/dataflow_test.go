package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptDataflow_ParamFlowsToLocal(t *testing.T) {
	src := []byte(`function handler(input: string) {
  const value = input;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) == 0 {
		t.Fatal("expected value_flow edges")
	}

	found := false
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing param input -> local value flow")
	}
}

func TestTypeScriptDataflow_ChainedAssignments(t *testing.T) {
	src := []byte(`function pipeline(input: string) {
  let a = input;
  let b = a;
  let c = b;
  return c;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) < 3 {
		t.Fatalf("expected at least 3 value_flow edges, got %d", len(flows))
	}

	var hasInputToA, hasAToB, hasBToC bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToName, hasNameToName, hasSuffixToName bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasCallToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "UNRS::[function]::[source]") && strings.Contains(string(edge.To), "::[value]::[") {
			hasCallToValue = true
			break
		}
	}
	if !hasCallToValue {
		t.Fatal("missing await source() -> local value flow")
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasCallToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "UNRS::[function]::[source]") && strings.Contains(string(edge.To), "::[value]::[") {
			hasCallToValue = true
			break
		}
	}
	if !hasCallToValue {
		t.Fatal("missing source<string>() -> local value flow")
	}
}

func TestTypeScriptDataflow_AsExpressionCallReturnsTo(t *testing.T) {
	src := []byte(`function source(): string { return "ok"; }

function driver() {
  const value = source() as string;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(string(edge.To), "::[value]::[") {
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasReturnsTo bool
	for _, edge := range rets {
		if strings.Contains(string(edge.To), "::[value]::[") {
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

func TestTypeScriptDataflow_TernaryExpressionFlowsBothBranchesToLocal(t *testing.T) {
	src := []byte(`function choose(flag: boolean, left: string, right: string) {
  const value = flag ? left : right;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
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

func TestTypeScriptDataflow_BinaryPlusFlowsBothSidesToLocal(t *testing.T) {
	src := []byte(`function join(left: string, right: string) {
  const value = left + right;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing binary + flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_BinaryNullishCoalescingFlowsBothSidesToLocal(t *testing.T) {
	src := []byte(`function choose(left: string | undefined, right: string) {
  const value = left ?? right;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing binary ?? flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_BinaryComparisonDoesNotFlowToLocal(t *testing.T) {
	src := []byte(`function compare(left: string, right: string) {
  const value = left === right;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(to, "::[value]::[") && (strings.Contains(from, "::[left]::[") || strings.Contains(from, "::[right]::[")) {
			t.Fatalf("unexpected comparison flow into local value: %s -> %s", from, to)
		}
	}
}

func TestTypeScriptDataflow_UnaryBangFlowsToLocal(t *testing.T) {
	src := []byte(`function negate(input: boolean) {
  const value = !input;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing !input -> local value flow")
	}
}

func TestTypeScriptDataflow_UnaryTypeofDoesNotFlowToLocal(t *testing.T) {
	src := []byte(`function describe(input: string) {
  const value = typeof input;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(to, "::[value]::[") && strings.Contains(from, "::[input]::[") {
			t.Fatalf("unexpected typeof flow into local value: %s -> %s", from, to)
		}
	}
}

func TestTypeScriptDataflow_ArrayLiteralFlowsElementsToLocal(t *testing.T) {
	src := []byte(`function build(left: string, right: string) {
  const value = [left, right];
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing array flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_ObjectLiteralFlowsValuesToLocal(t *testing.T) {
	src := []byte(`function build(left: string, right: string) {
  const value = { left, right: right };
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing object flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_SpreadElementFlowsIntoAggregate(t *testing.T) {
	src := []byte(`function build(input: string[]) {
  const value = [...input];
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing spread input -> local value flow")
	}
}

func TestTypeScriptDataflow_TemplateStringFlowsSubstitutionsToLocal(t *testing.T) {
	src := []byte("function build(left: string, right: string) {\n  const value = `${left}-${right}`;\n  return value;\n}\n")
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing template flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_ArrayDestructuringFlowsToLocals(t *testing.T) {
	src := []byte(`function pick(input: string[]) {
  const [first, second] = input;
  return first + second;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToFirst, hasInputToSecond bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToLeft, hasInputToAlias bool
	for _, edge := range flows {
		from := string(edge.From)
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	var hasFirst, hasSecond bool
	for _, edge := range rets {
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var hasParamName bool
	var hasParamVersion bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(string(n.ID), "::[name]::[") {
			hasParamName = true
		}
		if n.Kind == basetypes.KindParam && strings.Contains(string(n.ID), "::[version]::[") {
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
		from := string(edge.From)
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var hasParamFirst bool
	var hasParamSecond bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(string(n.ID), "::[first]::[") {
			hasParamFirst = true
		}
		if n.Kind == basetypes.KindParam && strings.Contains(string(n.ID), "::[second]::[") {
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
		from := string(edge.From)
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var hasValueParam bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && strings.Contains(string(n.ID), "::[value]::[") {
			hasValueParam = true
		}
	}
	if !hasValueParam {
		t.Fatalf("missing param node 'value' from nested destructured param, nodes: %v", paramNodeIDs(result))
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasFlow bool
	for _, edge := range flows {
		to := string(edge.To)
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	args := tsEdgesOfKind(result.Edges, basetypes.EdgeArgOf)
	if len(args) == 0 {
		t.Fatal("expected arg_of edges")
	}

	found := false
	for _, edge := range args {
		if strings.Contains(string(edge.From), "::[input]::[") && strings.Contains(string(edge.To), "[sink]") {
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
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	rets := tsEdgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	if len(rets) == 0 {
		t.Fatal("expected returns_to edges")
	}

	found := false
	for _, edge := range rets {
		if strings.Contains(string(edge.To), "::[result]::[") {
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
	result, err := extractor.Extract("test.ts", src)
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

func TestTypeScriptDataflow_ReadsThisField(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    return this.name;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for this.name")
	}
}

func TestTypeScriptDataflow_WritesTypedObjectField(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function rename(user: User) {
  user.name = "next";
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeWrites) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing write edge for user.name")
	}
}

func TestTypeScriptDataflow_WritesFieldFromNewExpressionType(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function build() {
  const user = new User();
  user.name = "ok";
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeWrites) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing write edge for new User().name")
	}
}

func TestTypeScriptDataflow_ReadsThisFieldIntoLocalValueFlow(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    const value = this.name;
    return value;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	var hasFieldToValue bool
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow) {
		if string(edge.From) == string(fieldID) && strings.Contains(string(edge.To), "::[value]::[") {
			hasFieldToValue = true
			break
		}
	}
	if !hasFieldToValue {
		t.Fatal("missing field User.name -> local value flow for this.name")
	}
}

func TestTypeScriptDataflow_ReadsTypedFieldIntoLocalValueFlow(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function pick(user: User) {
  const value = user.name;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	var hasFieldToValue bool
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow) {
		if string(edge.From) == string(fieldID) && strings.Contains(string(edge.To), "::[value]::[") {
			hasFieldToValue = true
			break
		}
	}
	if !hasFieldToValue {
		t.Fatal("missing field User.name -> local value flow for user.name")
	}
}

func TestTypeScriptDataflow_ReadsThisFieldInDirectReturn(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    return this.name;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for direct return this.name")
	}
}

func TestTypeScriptDataflow_ReadsTypedFieldInDirectReturn(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function getName(user: User) {
  return user.name;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for direct return user.name")
	}
}

func TestTypeScriptDataflow_ReadsStaticField(t *testing.T) {
	src := []byte(`class User {
  static version: string;

  getVersion() {
    return User.version;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "version")
	if fieldID == "" {
		t.Fatal("expected field node User.version")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			if edge.Meta[basetypes.MetaIsStaticAccess] != true {
				t.Fatalf("expected static access metadata, got %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing read edge for User.version")
}

func TestTypeScriptDataflow_ReadsFieldThroughStringSubscript(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function getName(user: User) {
  return user["name"];
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			return
		}
	}
	t.Fatal("missing read edge for user[\"name\"]")
}

func TestTypeScriptDataflow_ReadsFieldThroughOptionalChain(t *testing.T) {
	src := []byte(`class User {
  profile: Profile;
}

class Profile {
  name: string;
}

function getName(user: User) {
  return user?.profile?.name;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "Profile", "name")
	if fieldID == "" {
		t.Fatal("expected field node Profile.name")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "Profile" && edge.To == fieldID {
			return
		}
	}
	t.Fatal("missing read edge for user?.profile?.name")
}

func tsEdgesOfKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) []*basetypes.Edge {
	var out []*basetypes.Edge
	for _, edge := range edges {
		if edge.Kind == kind {
			out = append(out, edge)
		}
	}
	return out
}

func tsFindFieldNodeID(result *basetypes.ExtractionResult, receiver, name string) basetypes.NodeString {
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Name != name {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] == receiver {
			return node.ID
		}
	}
	return ""
}

func paramNodeIDs(result *basetypes.ExtractionResult) []string {
	var out []string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			out = append(out, string(n.ID))
		}
	}
	return out
}

func flowSummary(result *basetypes.ExtractionResult) []string {
	var out []string
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			out = append(out, string(e.From)+" → "+string(e.To))
		}
	}
	return out
}
