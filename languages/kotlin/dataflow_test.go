package kotlin

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestKotlinDataflow_ValDeclarationCreatesLocal(t *testing.T) {
	src := []byte(`fun test() {
    val x = 42
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			return
		}
	}
	t.Fatal("expected local node 'x' not found")
}

func TestKotlinDataflow_ValueFlowFromParamToLocal(t *testing.T) {
	src := []byte(`fun test(a: Int) {
    val x = a
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var paramID string
	var localID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && n.Name == "a" {
			paramID = n.ID
		}
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localID = n.ID
		}
	}
	if paramID == "" {
		t.Fatal("expected param node 'a'")
	}
	if localID == "" {
		t.Fatal("expected local node 'x'")
	}
	var foundValueFlow bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == localID {
			foundValueFlow = true
			break
		}
	}
	if !foundValueFlow {
		t.Fatal("expected EdgeValueFlow from param a to local x")
	}
}

func TestKotlinDataflow_CallResultReturnsTo(t *testing.T) {
	src := []byte(`fun getValue(): Int = 42
fun caller() {
    val x = getValue()
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var localID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "caller" {
			funcNode = n
		}
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localID = n.ID
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'caller'")
	}
	if localID == "" {
		t.Fatal("expected local node 'x'")
	}
	var returnsEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == localID {
			returnsEdge = edge
			break
		}
	}
	if returnsEdge == nil {
		t.Fatal("expected EdgeReturnsTo to local x for getValue() call")
	}
	if returnsEdge.Meta == nil {
		t.Fatal("expected meta on return edge")
	}
	target, _ := returnsEdge.Meta[basetypes.MetaCalleeTarget].(string)
	identity := result.EndpointIdentity(target)
	if result.EdgeSourceIdentity(returnsEdge).SymbolName() != "getValue" || identity.IsResolved || identity.NodeKind != basetypes.KindFunction ||
		identity.Name != "getValue" || identity.Language != basetypes.LanguageKotlin ||
		identity.ArgCount == nil || !identity.ArgCount.IsExact() || identity.ArgCount.Min != 0 {
		t.Fatalf("unexpected callee identity %s: %+v", target, identity)
	}
}

func TestKotlinDataflow_AssignmentCreatesLocal(t *testing.T) {
	src := []byte(`fun test() {
    var x: Int
    x = 10
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			return
		}
	}
	t.Fatal("expected local node 'x' not found")
}

func TestKotlinDataflow_ReturnCallExpression(t *testing.T) {
	src := []byte(`fun getValue(): Int = 42
fun producer(): Int {
    return getValue()
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var producerID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "producer" {
			producerID = n.ID
			break
		}
	}
	if producerID == "" {
		t.Fatal("expected function node 'producer'")
	}
	var returnsEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == producerID {
			returnsEdge = edge
			break
		}
	}
	if returnsEdge == nil {
		t.Fatal("expected EdgeReturnsTo to producer from return expression")
	}
	if result.EdgeSourceIdentity(returnsEdge).Name != "getValue" {
		t.Fatalf("expected callee 'getValue' in From field, got %s", returnsEdge.From)
	}
}

func TestKotlinDataflow_MultipleParamValueFlow(t *testing.T) {
	src := []byte(`fun add(a: Int, b: Int): Int {
    val sum = a + b
    return sum
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paramA := ""
	paramB := ""
	localSum := ""
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && n.Name == "a" {
			paramA = n.ID
		}
		if n.Kind == basetypes.KindParam && n.Name == "b" {
			paramB = n.ID
		}
		if n.Kind == basetypes.KindLocal && n.Name == "sum" {
			localSum = n.ID
		}
	}
	if paramA == "" || paramB == "" {
		t.Fatal("expected param nodes a and b")
	}
	if localSum == "" {
		t.Fatal("expected local node 'sum'")
	}
	var valueFlowFromA, valueFlowFromB bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramA && edge.To == localSum {
			valueFlowFromA = true
		}
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramB && edge.To == localSum {
			valueFlowFromB = true
		}
	}
	if !valueFlowFromA {
		t.Fatal("expected EdgeValueFlow from param a to local sum")
	}
	if !valueFlowFromB {
		t.Fatal("expected EdgeValueFlow from param b to local sum")
	}
}

func TestKotlinDataflow_InstanceFieldReadUnresolvedFallback(t *testing.T) {
	src := []byte(`class User {
    var name: String = ""
}
fun readName(u: User) {
    val n = u.name
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasReadEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			toStr := result.EdgeTargetIdentity(e).SymbolName()
			if strings.Contains(toStr, "name") {
				hasReadEdge = true
				break
			}
		}
	}
	if !hasReadEdge {
		t.Fatal("expected EdgeReads for u.name (resolved or unresolved)")
	}
}

func TestKotlinDataflow_InstanceFieldWriteUnresolvedFallback(t *testing.T) {
	src := []byte(`class Config {
    var value: Int = 0
}
fun setConfig(c: Config) {
    c.value = 42
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasWriteEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites {
			toStr := result.EdgeTargetIdentity(e).SymbolName()
			if strings.Contains(toStr, "value") {
				hasWriteEdge = true
				break
			}
		}
	}
	if !hasWriteEdge {
		t.Fatal("expected EdgeWrites for c.value = 42 (resolved or unresolved)")
	}
}

func TestKotlinDataflow_ThisFieldReadUnresolvedFallback(t *testing.T) {
	src := []byte(`class Service {
    var status: String = "ok"
    fun check() {
        val s = this.status
    }
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasReadEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			toStr := result.EdgeTargetIdentity(e).SymbolName()
			if strings.Contains(toStr, "status") {
				hasReadEdge = true
				break
			}
		}
	}
	if !hasReadEdge {
		t.Fatal("expected EdgeReads for this.status (resolved or unresolved)")
	}
}

func TestKotlinDataflow_HigherOrderDefaultAndExtensionCalls(t *testing.T) {
	src := []byte(`fun greet(name: String, suffix: String = "!"): String = name + suffix
fun Int.bump(delta: Int = 1): Int = this + delta
fun apply(op: (Int) -> Int, value: Int): Int = op(value)
fun inc(value: Int): Int = value + 1
fun run() {
    greet("a")
    1.bump()
    apply(::inc, 2)
}
`)
	extractor := NewKotlinExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("higher-order.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var greet, bump *basetypes.Node
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		switch node.Name {
		case "greet":
			greet = node
		case "bump":
			bump = node
		}
	}
	if greet == nil || greet.ArgCount == nil || !greet.ArgCount.Contains(2) {
		t.Fatalf("default-argument function shape is incorrect: %#v", greet)
	}
	if greet.ArgCount.String() != "1..2" {
		t.Fatalf("default-argument function range = %s, want 1..2", greet.ArgCount.String())
	}
	if bump == nil || bump.ArgCount == nil || !bump.ArgCount.Contains(1) {
		t.Fatalf("extension function shape is incorrect: %#v", bump)
	}
	if bump.ArgCount.String() != "0..1" {
		t.Fatalf("extension default-argument range = %s, want 0..1", bump.ArgCount.String())
	}
	if receiver, _ := bump.Meta[basetypes.MetaReceiver].(string); receiver != "Int" {
		t.Fatalf("extension receiver metadata = %q, want Int", receiver)
	}
	var applyFunctionRef, applyValue, greetValue bool
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf || edge.Meta == nil {
			continue
		}
		position, _ := edge.Meta[basetypes.MetaArgIndex].(int)
		to := result.EdgeTargetIdentity(edge)
		from := result.EdgeSourceIdentity(edge)
		if to.Name == "apply" && position == 1 && from.Name == "inc" && from.NodeKind == basetypes.KindFunction {
			applyFunctionRef = true
		}
		if to.Name == "apply" && position == 2 && from.Name == "2" {
			applyValue = true
		}
		if to.Name == "greet" && position == 1 && strings.Contains(from.Name, "a") {
			greetValue = true
		}
	}
	if !applyFunctionRef || !applyValue || !greetValue {
		t.Fatalf("higher-order/default arg_of edges missing: function_ref=%v value=%v default_call=%v", applyFunctionRef, applyValue, greetValue)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReads {
			continue
		}
		if from := result.EdgeSourceIdentity(edge); from.Name == "run" && result.EdgeTargetIdentity(edge).SymbolName() == "bump" {
			t.Fatalf("extension call target was emitted as a field read: %#v", edge)
		}
	}
}
