package golang

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoPackageClosureDeclarationsAreP0 verifies optional closure processing does not own declarations.
func TestGoPackageClosureDeclarationsAreP0(t *testing.T) {
	const source = `package sample
type Record struct{ Value int }
var table = []struct{ build func(Record) Record }{
 {build: func(input Record) Record { local := input; return local }},
}
`
	options := pipeline.DefaultExtractOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageClosures: true}
	result, err := NewGoExtractorWithOptions(options).Extract("p0-closures.go", []byte(source), nil)
	require.NoError(t, err)
	closure := goClosureAtText(t, result, source, "func(input")
	require.Equal(t, basetypes.ArityPtr(basetypes.ExactArity(1)), closure.ArgCount)
	require.Equal(t, true, closure.Meta[basetypes.MetaIsClosure])
	require.Equal(t, "Record", closure.Meta[basetypes.MetaReturnType])
	file := goFixtureNode(t, result, basetypes.KindFile, "")
	param := goFixtureNode(t, result, basetypes.KindParam, "input")
	local := goFixtureNode(t, result, basetypes.KindLocal, "local")
	requireGoFixtureEdge(t, result, file.ID, closure.ID, basetypes.EdgeDefines)
	requireGoFixtureEdge(t, result, param.ID, closure.ID, basetypes.EdgeParamOf)
	requireGoFixtureEdge(t, result, local.ID, closure.ID, basetypes.EdgeMemberOf)
	returnEdge := goFixtureEdgeNamed(t, result, closure.ID, "Record", basetypes.EdgeReturns)
	require.Equal(t, basetypes.KindType, basetypes.ToNodeFromID(returnEdge.To).NodeKind)
	for _, edge := range result.Edges {
		require.False(t, edge.Kind == basetypes.EdgeMemberOf && edge.From == closure.ID && edge.To == file.ID)
		require.NotEqual(t, basetypes.EdgeCaptures, edge.Kind)
	}
	assertGoFixtureSemanticContracts(t, result)
}

// TestGoPackageCallbackBodiesKeepFacts checks the callback-table shape that previously emitted file reads and writes.
func TestGoPackageCallbackBodiesKeepFacts(t *testing.T) {
	const source = `package sample
type Record struct{ Value int }
func consume(int) {}
func target() {}
var shared = 7
var rules = []struct{ build func(*Record) Record }{
 {build: func(input *Record) Record {
  input.Value++
  consume(input.Value)
  _ = target
  consume(shared)
  return Record{Value: input.Value}
 }},
}
var lookup = map[string]func(*Record) Record{"build": func(other *Record) Record { return Record{Value: other.Value} }}
`
	result, err := NewGoExtractor().Extract("package-callbacks.go", []byte(source), nil)
	require.NoError(t, err)
	closure := goClosureAtText(t, result, source, "func(input")
	mapped := goClosureAtText(t, result, source, "func(other")
	goFixtureEdgeNamed(t, result, closure.ID, "Value", basetypes.EdgeWrites)
	goFixtureEdgeNamed(t, result, closure.ID, "Value", basetypes.EdgeReads)
	call := goFixtureEdgeNamed(t, result, closure.ID, "consume", basetypes.EdgeCalls)
	require.Equal(t, basetypes.ToNodeFromID(closure.ID).Name, basetypes.ToNodeFromID(call.From).Name)
	goFixtureEdgeNamed(t, result, closure.ID, "Record", basetypes.EdgeInstantiates)
	goFixtureEdgeNamed(t, result, closure.ID, "target", basetypes.EdgeReferences)
	goFixtureEdgeNamed(t, result, closure.ID, "shared", basetypes.EdgeCaptures)
	goFixtureEdgeNamed(t, result, mapped.ID, "Value", basetypes.EdgeReads)
	goFixtureEdgeNamed(t, result, mapped.ID, "Record", basetypes.EdgeInstantiates)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites {
			require.NotEqual(t, basetypes.KindFile, basetypes.ToNodeFromID(edge.From).NodeKind)
		}
	}
	assertGoFixtureSemanticContracts(t, result)
}

// TestGoLiteralCallsSeparateCreationAndExecution verifies IIFE shells never call themselves.
func TestGoLiteralCallsSeparateCreationAndExecution(t *testing.T) {
	const source = `package sample
func source() string { return "seed" }
func sink(string) {}
var seed = source()
var unused = func(p string) string { return p }
var eager = (func(q string) string { return q })(seed)
func Run(value string) {
 (func(r string) { sink(r) })(value)
 _ = func() { sink(value) }
 go (func() { sink(value) })()
}
var nested = func() int { return func() int { return 1 }() }()
`
	result, err := NewGoExtractor().Extract("literal-calls.go", []byte(source), nil)
	require.NoError(t, err)
	file, run := goFixtureNode(t, result, basetypes.KindFile, ""), goFixtureNode(t, result, basetypes.KindFunction, "Run")
	unused := goClosureAtText(t, result, source, "func(p")
	eager := goClosureAtText(t, result, source, "func(q")
	direct := goClosureAtText(t, result, source, "func(r")
	uncalled := goClosureAtText(t, result, source, "func() { sink(value) }")
	spawned := goClosureAtText(t, result, source, "func() { sink(value) })")
	outerIIFE := goClosureAtText(t, result, source, "func() int { return func()")
	innerIIFE := goClosureAtText(t, result, source, "func() int { return 1 }")
	goFixtureEdgeNamed(t, result, file.ID, "source", basetypes.EdgeCalls)
	eagerCall := requireGoFixtureEdge(t, result, file.ID, eager.ID, basetypes.EdgeCalls)
	require.Equal(t, "6:13", goFixturePosition(eagerCall))
	require.Equal(t, basetypes.OriginASTResolved, eagerCall.Origin)
	directCall := requireGoFixtureEdge(t, result, run.ID, direct.ID, basetypes.EdgeCalls)
	require.Equal(t, "8:2", goFixturePosition(directCall))
	require.Equal(t, basetypes.OriginASTResolved, directCall.Origin)
	requireGoFixtureEdge(t, result, run.ID, spawned.ID, basetypes.EdgeCalls)
	spawn := requireGoFixtureEdge(t, result, run.ID, spawned.ID, basetypes.EdgeSpawns)
	require.Equal(t, "10:5", goFixturePosition(spawn))
	require.Equal(t, basetypes.MetaModeGoroutine, spawn.Meta[basetypes.MetaMode])
	requireGoFixtureEdge(t, result, file.ID, outerIIFE.ID, basetypes.EdgeCalls)
	requireGoFixtureEdge(t, result, outerIIFE.ID, innerIIFE.ID, basetypes.EdgeCalls)
	requireGoFixtureEdge(t, result, innerIIFE.ID, outerIIFE.ID, basetypes.EdgeMemberOf)
	for _, closure := range []*basetypes.Node{direct, uncalled, spawned} {
		requireGoFixtureEdge(t, result, closure.ID, run.ID, basetypes.EdgeMemberOf)
		goFixtureEdgeNamed(t, result, closure.ID, "sink", basetypes.EdgeCalls)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeSpawns {
			continue
		}
		require.NotEqual(t, unused.ID, edge.To, "unused literal must not gain an execution edge")
		require.NotEqual(t, uncalled.ID, edge.To, "literal construction must not gain an execution edge")
		require.NotEqual(t, edge.From, edge.To, "IIFE shell must belong to the outer callable or file")
	}
	// Package initializer argument/return value flow is a separate existing limitation;
	// this regression promises the real call and declared signature, not a synthetic file walker.
	goFixtureEdgeNamed(t, result, eager.ID, "string", basetypes.EdgeReturns)
	assertGoFixtureSemanticContracts(t, result)
}

// goFixturePosition renders a complete public source coordinate for exact assertions.
func goFixturePosition(edge *basetypes.Edge) string {
	return fmt.Sprintf("%d:%d", edge.Line, edge.SourceCol)
}

// goClosureAtText finds a canonical declaration using its exact source anchor.
func goClosureAtText(t *testing.T, result *basetypes.ExtractionResult, source, text string) *basetypes.Node {
	t.Helper()
	offset := strings.Index(source, text)
	require.GreaterOrEqual(t, offset, 0, "missing literal %q", text)
	line := strings.Count(source[:offset], "\n") + 1
	col := offset - strings.LastIndex(source[:offset], "\n")
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == line && node.StartCol == col {
			return node
		}
	}
	t.Fatalf("missing closure at %d:%d (%s)", line, col, text)
	return nil
}

// goFixtureNode finds a declared fixture symbol by kind and exact name.
func goFixtureNode(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	t.Helper()
	for _, node := range result.Nodes {
		if node.Kind == kind && (name == "" || node.Name == name) {
			return node
		}
	}
	t.Fatalf("missing %s %q", kind, name)
	return nil
}

// requireGoFixtureEdge checks exact canonical source and target endpoints.
func requireGoFixtureEdge(t *testing.T, result *basetypes.ExtractionResult, from, to string, kind basetypes.EdgeKind) *basetypes.Edge {
	t.Helper()
	for _, edge := range result.Edges {
		if edge.Kind == kind && edge.From == from && edge.To == to {
			return edge
		}
	}
	t.Fatalf("missing %s %s -> %s", kind, from, to)
	return nil
}

// goFixtureEdgeNamed checks a fact's exact source and structured target name.
func goFixtureEdgeNamed(t *testing.T, result *basetypes.ExtractionResult, from, name string, kind basetypes.EdgeKind) *basetypes.Edge {
	t.Helper()
	for _, edge := range result.Edges {
		if edge.Kind == kind && edge.From == from && basetypes.ToNodeFromID(edge.To).Name == name {
			return edge
		}
	}
	t.Fatalf("missing %s %s -> %s", kind, from, name)
	return nil
}

// assertGoFixtureSemanticContracts rejects malformed endpoint kinds instead of tolerating invalid facts.
func assertGoFixtureSemanticContracts(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	for _, edge := range result.Edges {
		contract, known := basetypes.EdgeSemanticContractFor(edge.Kind)
		if !known {
			continue
		}
		fromKind, toKind := basetypes.ToNodeFromID(edge.From).NodeKind, basetypes.ToNodeFromID(edge.To).NodeKind
		if from := result.NodeByID(edge.From); from != nil {
			fromKind = from.Kind
		}
		if to := result.NodeByID(edge.To); to != nil {
			toKind = to.Kind
		}
		require.Contains(t, contract.From, fromKind, "%s source: %s", edge.Kind, edge.From)
		require.Contains(t, contract.To, toKind, "%s target: %s", edge.Kind, edge.To)
	}
}
