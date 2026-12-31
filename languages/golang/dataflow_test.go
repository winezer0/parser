package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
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
		if result.EdgeSourceIdentity(e).SymbolName() == "x" && result.EdgeTargetIdentity(e).SymbolName() == "y" {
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
		if result.EdgeSourceIdentity(e).SymbolName() == "input" && result.EdgeTargetIdentity(e).SymbolName() == "a" {
			hasInputToA = true
		}
		if result.EdgeSourceIdentity(e).SymbolName() == "a" && result.EdgeTargetIdentity(e).SymbolName() == "b" {
			hasAToB = true
		}
		if result.EdgeSourceIdentity(e).SymbolName() == "b" && result.EdgeTargetIdentity(e).SymbolName() == "c" {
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
		if result.EdgeSourceIdentity(e).SymbolName() == "input" && result.EdgeTargetIdentity(e).SymbolName() == "Sink" {
			if caller, _ := e.Meta[basetypes.MetaCallerCallable].(string); caller == "" {
				t.Fatal("arg_of missing caller_callable")
			}
			found = true
			break
		}
	}
	if !found {
		t.Error("missing arg_of: param input UNRS::[local]::[method]::[Sink]")
	}
}

func TestGoDataflow_NestedCallArgOf(t *testing.T) {
	src := []byte(`package foo

import "os/exec"

func Driver(input string) {
	exec.Command("sh", "-c", input).Run()
}
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		if result.EdgeSourceIdentity(edge).SymbolName() == "input" && result.EdgeTargetIdentity(edge).SymbolName() == "Command" {
			return
		}
	}
	t.Fatalf("missing nested call arg_of from input to exec.Command; edges=%#v", result.Edges)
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
		if result.EdgeTargetIdentity(e).SymbolName() == "v" {
			if ct, ok := e.Meta[basetypes.MetaCalleeTarget].(string); ok && result.EndpointIdentity(ct).SymbolName() == "Source" {
				fromNode := result.EdgeSourceIdentity(e)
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

func TestGoDataflow_ReturnCallMemberPreservesCallee(t *testing.T) {
	src := []byte(`package foo

type User struct{ Name string }

func Source() User { return User{Name: "alice"} }
func Wrapper() string { return Source().Name }
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		from := result.EdgeSourceIdentity(edge)
		to := result.EdgeTargetIdentity(edge)
		if from.Name == "Source" && to.Name == "Wrapper" {
			return
		}
	}
	t.Fatal("expected returns_to from Source to Wrapper for return Source().Name")
}

func TestGoDataflow_ReturnCallPreservesArgumentBinding(t *testing.T) {
	src := []byte(`package foo

type Runner struct{}

func Sink(value string) string { return value }
func (Runner) Run(value string) string { return Sink(value) }
func Forward(r Runner, value string) string { return r.Run(value) }
	`)
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{name: "base"}, {name: "full", options: pipeline.FullValueFlowOptions()}} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("foo.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}

			counts := map[string]int{"Sink": 0, "Run": 0}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				from := result.EdgeSourceIdentity(edge)
				to := result.EdgeTargetIdentity(edge)
				position, ok := edge.Meta[basetypes.MetaArgIndex].(int)
				if from.NodeKind == basetypes.KindParam && from.Name == "value" && ok && position == 1 {
					if _, expected := counts[to.Name]; expected {
						counts[to.Name]++
					}
				}
				if _, exists := edge.Meta[basetypes.MetaSemanticCategory]; exists {
					t.Fatalf("return call argument was marked as a statement call: %+v", edge.Meta)
				}
			}
			for name, count := range counts {
				if count != 1 {
					t.Fatalf("return-call argument bindings to %s = %d, want 1", name, count)
				}
			}
		})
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
		if result.EdgeSourceIdentity(e).SymbolName() == "items" && result.EdgeTargetIdentity(e).SymbolName() == "item" {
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
		if result.EdgeSourceIdentity(e).SymbolName() == "payload" && result.EdgeTargetIdentity(e).SymbolName() == "Write" {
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
			if result.EdgeSourceIdentity(e).SymbolName() == "x" && result.EdgeTargetIdentity(e).SymbolName() == "y" {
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
		if strings.Contains(result.EdgeSourceIdentity(e).Name, "hello") || result.EdgeSourceIdentity(e).SymbolName() == "literal" {
			t.Errorf("unexpected arg_of from literal: %+v", e)
		}
	}
}

func TestGoDataflow_LocalBindingShadowsBuiltin(t *testing.T) {
	src := []byte(`package foo

func Sink(s string) {}

func Driver() {
	complex := "value"
	Sink(complex)
}
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range edgesOfKind(result.Edges, basetypes.EdgeArgOf) {
		if result.EdgeSourceIdentity(edge).SymbolName() == "complex" && result.EdgeTargetIdentity(edge).SymbolName() == "Sink" {
			return
		}
	}
	t.Fatal("local binding named like a builtin did not produce arg_of")
}

func TestGoDataflow_BaseAndFullOwnership(t *testing.T) {
	src := []byte(`package foo

func Source() string { return "value" }
func Sink(string) {}

func Driver(input string) string {
	direct := input
	complex := input + "!"
	Sink(input)
	Sink(input + "!")
	result := Source()
	return complex
}

`)
	tests := []struct {
		name         string
		options      pipeline.ExtractOptions
		wantDirect   bool
		wantComplex  bool
		wantSinkArgs int
	}{
		{
			name:         "base only keeps direct bindings",
			options:      pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}},
			wantDirect:   true,
			wantComplex:  false,
			wantSinkArgs: 1,
		},
		{
			name:         "full adds complex bindings once",
			options:      pipeline.FullValueFlowOptions(),
			wantDirect:   true,
			wantComplex:  true,
			wantSinkArgs: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(tt.options).Extract("foo.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := countGoFlowEdges(result, "input", "direct"); got != boolCount(tt.wantDirect) {
				t.Fatalf("direct flow count = %d, want %d", got, boolCount(tt.wantDirect))
			}
			if got := countGoFlowEdges(result, "input", "complex"); got != boolCount(tt.wantComplex) {
				t.Fatalf("complex flow count = %d, want %d", got, boolCount(tt.wantComplex))
			}
			if got := countGoArgEdges(result, "input", "Sink"); got != tt.wantSinkArgs {
				t.Fatalf("Sink arg edge count = %d, want %d", got, tt.wantSinkArgs)
			}
			if len(edgesOfKind(result.Edges, basetypes.EdgeReturnsTo)) == 0 {
				t.Fatal("call result binding should remain available")
			}
		})
	}
}

func TestGoDataflow_FullValueFlowCandidateScope(t *testing.T) {
	src := []byte(`package sample

func Driver(input string) string {
	value := input + "!"
	return value
}

func Other(input string) string {
	value := input + "?"
	return value
}
`)
	baseOptions := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}
	baseResult, err := NewGoExtractorWithOptions(baseOptions).Extract("sample.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var driverID string
	for _, node := range baseResult.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "Driver" {
			driverID = node.ID
			break
		}
	}
	if driverID == "" {
		t.Fatal("Driver function ID was not extracted")
	}
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowForCandidates(driverID)).Extract("sample.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := countGoFlowEdges(result, "input", "value"); got != 1 {
		t.Fatalf("candidate full-flow edge count = %d, want 1", got)
	}
}

func countGoFlowEdges(result *basetypes.ExtractionResult, fromName, toName string) int {
	count := 0
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		if result.EdgeSourceIdentity(edge).Name == fromName && result.EdgeTargetIdentity(edge).Name == toName {
			count++
		}
	}
	return count
}

func countGoArgEdges(result *basetypes.ExtractionResult, fromName, calleeName string) int {
	count := 0
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		if result.EdgeSourceIdentity(edge).Name == fromName && result.EdgeTargetIdentity(edge).SymbolName() == calleeName {
			count++
		}
	}
	return count
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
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

// TestGoFullFlowExpressionSourcesPreserveParameterEndpoints verifies index, slice, and assertion sources.
func TestGoFullFlowExpressionSourcesPreserveParameterEndpoints(t *testing.T) {
	const source = `package sample
func sink(string) {}
func run(values []string, value any) {
	sink(values[0])
	sink(values[1:])
	sink(value.(string))
}`
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("expressions.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && (node.Name == "values" || node.Name == "value") {
			params[node.Name] = node.ID
		}
	}
	seen := map[string]int{}
	readArguments := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || result.EdgeTargetIdentity(edge).Name != "sink" || edge.Meta[basetypes.MetaArgIndex] != 1 {
			continue
		}
		if result.EdgeSourceIdentity(edge).Name == goAccessValueName {
			readArguments++
		}
		for name, id := range params {
			if edge.From == id {
				seen[name]++
			}
		}
	}
	if seen["values"] != 1 || seen["value"] != 1 || readArguments != 1 {
		t.Fatalf("argument sources = %#v, read arguments=%d, want values=1 value=1 read=1", seen, readArguments)
	}
}
