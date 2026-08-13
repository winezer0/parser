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
	if target != "getValue" {
		t.Fatalf("expected callee_target getValue, got %s", target)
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
	if !strings.Contains(returnsEdge.From, "getValue") {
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
			toStr := e.To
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
			toStr := e.To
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
			toStr := e.To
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
