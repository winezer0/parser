package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoDataflow_ParamFlowsToLocal(t *testing.T) {
	src := []byte(`package foo

func Handler(x int) int {
	y := x
	return y
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := edgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) == 0 {
		t.Fatal("no value_flow edges found")
	}

	// verify param x -> local y flow exists -> local y exists
	found := false
	for _, e := range flows {
		if strings.Contains(e.From, "::[x]::[") && strings.Contains(e.To, "::[y]::[") {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing value_flow from param x to local y")
	}
}

func TestGoDataflow_ChainedAssignments(t *testing.T) {
	src := []byte(`package foo

func Pipeline(input string) string {
	a := input
	b := a
	c := b
	return c
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := edgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	if len(flows) < 3 {
		t.Fatalf("expected at least 3 value_flow edges, got %d", len(flows))
	}

	// Verify chained assignment flow
	hasInputToA := false
	hasAToB := false
	hasBToC := false
	for _, e := range flows {
		if strings.Contains(e.From, "::[input]::[") && strings.Contains(e.To, "::[a]::[") {
			hasInputToA = true
		}
		if strings.Contains(e.From, "::[a]::[") && strings.Contains(e.To, "::[b]::[") {
			hasAToB = true
		}
		if strings.Contains(e.From, "::[b]::[") && strings.Contains(e.To, "::[c]::[") {
			hasBToC = true
		}
	}
	if !hasInputToA {
		t.Error("missing flow: input -> a")
	}
	if !hasAToB {
		t.Error("missing flow: a -> b")
	}
	if !hasBToC {
		t.Error("missing flow: b -> c")
	}
}

func TestGoDataflow_CallArgOf(t *testing.T) {
	src := []byte(`package foo

func Sink(s string) {}

func Driver(input string) {
	Sink(input)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	args := edgesOfKind(result.Edges, basetypes.EdgeArgOf)
	if len(args) == 0 {
		t.Fatal("no arg_of edges found")
	}

	// Verify param input UNRS::[local]::[method]::[Sink]
	found := false
	for _, e := range args {
		if strings.Contains(e.From, "::[input]::[") && strings.Contains(e.To, "[Sink]") {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing arg_of: param input UNRS::[local]::[method]::[Sink]")
	}
}

func TestGoDataflow_CallReturnsTo(t *testing.T) {
	src := []byte(`package foo

func Source() string { return "hi" }

func Driver() {
	v := Source()
	_ = v
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := edgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	if len(rets) == 0 {
		t.Fatal("no returns_to edges found")
	}

	found := false
	for _, e := range rets {
		assertNoNestedGoUnresolvedEndpoint(t, e.From)
		if strings.Contains(e.To, "::[v]::[") {
			if ct, ok := e.Meta[basetypes.MetaCalleeTarget].(string); ok && strings.Contains(ct, "[Source]") {
				fromNode := basetypes.ParseToNode(e.From)
				if fromNode.NodeKind != basetypes.KindFunction {
					t.Fatalf("returns_to source kind = %s, want function", fromNode.NodeKind)
				}
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("missing returns_to placeholder for v := Source()")
	}
}

func assertNoNestedGoUnresolvedEndpoint(t *testing.T, endpoint string) {
	t.Helper()
	if strings.Count(endpoint, basetypes.UnresolvedNodePrefix) > 1 {
		t.Fatalf("nested UNRS endpoint: %s", endpoint)
	}
}

func TestGoDataflow_RangeClause(t *testing.T) {
	src := []byte(`package foo

func Range(items []string) {
	for _, item := range items {
		_ = item
	}
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := edgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	found := false
	for _, e := range flows {
		if strings.Contains(e.From, "::[items]::[") && strings.Contains(e.To, "::[item]::[") {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing range flow: items -> item")
	}
}

func TestGoDataflow_MethodCall(t *testing.T) {
	src := []byte(`package foo

type Sink struct{}

func (s *Sink) Write(data string) {}

func Driver(s *Sink, payload string) {
	s.Write(payload)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	args := edgesOfKind(result.Edges, basetypes.EdgeArgOf)
	found := false
	for _, e := range args {
		if strings.Contains(e.From, "::[payload]::[") && strings.Contains(e.To, "[Write]") {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing arg_of: param:payload -> *.Write")
	}
}

func TestGoDataflow_LocalNodes(t *testing.T) {
	src := []byte(`package foo

func Handler(x int) int {
	y := x + 1
	return y
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	locals := nodesOfKind(result.Nodes, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Fatal("no KindLocal nodes found")
	}

	// verify local nodes have correct MemberOf edges
	hasMemberOf := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf {
			for _, l := range locals {
				if e.From == l.ID {
					hasMemberOf = true
					break
				}
			}
		}
	}
	if !hasMemberOf {
		t.Error("KindLocal nodes should have EdgeMemberOf edges")
	}
}

func TestGoDataflow_ClosureNotRecurse(t *testing.T) {
	src := []byte(`package foo

func Outer(x int) {
	f := func(y int) int {
		return x + y
	}
	_ = f
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// closure body should not leak to outer scope
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			if strings.Contains(e.From, "::[x]::[") && strings.Contains(e.To, "::[y]::[") {
				t.Error("closure body leaked to outer scope")
			}
		}
	}
}

func TestGoDataflow_NoEdgesFromConstants(t *testing.T) {
	src := []byte(`package foo

func Sink(s string) {}

func Driver() {
	Sink("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// string literals should not produce arg_of edges
	args := edgesOfKind(result.Edges, basetypes.EdgeArgOf)
	for _, e := range args {
		if strings.Contains(e.From, `"hello"`) || strings.Contains(e.From, "literal") {
			t.Errorf("unexpected arg_of from literal: %+v", e)
		}
	}
}

func TestGoDataflow_ReturnPosition(t *testing.T) {
	src := []byte(`package foo

func MultiReturn() (int, string) {
	return 42, "ok"
}

func Driver() {
	a, b := MultiReturn()
	_ = a
	_ = b
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	rets := edgesOfKind(result.Edges, basetypes.EdgeReturnsTo)
	if len(rets) < 2 {
		t.Fatalf("expected at least 2 returns_to edges, got %d", len(rets))
	}

	hasPos0, hasPos1 := false, false
	for _, e := range rets {
		if pos, ok := e.Meta[basetypes.MetaReturnPosition].(int); ok {
			if pos == 0 {
				hasPos0 = true
			}
			if pos == 1 {
				hasPos1 = true
			}
		}
	}
	if !hasPos0 {
		t.Error("missing returns_to with position 0")
	}
	if !hasPos1 {
		t.Error("missing returns_to with position 1")
	}
}
