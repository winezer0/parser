package golang

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestGoImportedSelectorKindsAndOwners verifies actual package values and callback reads stay distinct.
func TestGoImportedSelectorKindsAndOwners(t *testing.T) {
	const source = `package sample
import clock "time"
import "math"
import "fmt"
import dep "example.com/dependency"
const noMemLimit = int64(math.MaxInt64)
var direct = clock.Second
var now = func() clock.Time { return clock.Now().UTC().Truncate(clock.Second) }
var values = []any{clock.Second, func() { fmt.Println(clock.Second) }, clock.Second}
var callback = fmt.Sprintf
var unknown = dep.Value
`
	result, err := NewGoExtractor().Extract("selector-values.go", []byte(source), nil)
	require.NoError(t, err)
	first := goClosureAtText(t, result, source, "func() clock.Time")
	second := goClosureAtText(t, result, source, "func() { fmt.Println")
	file := goFixtureNode(t, result, basetypes.KindFile, "")
	owners := map[string]string{file.ID: "file", first.ID: "now", second.ID: "callback"}
	var facts []string
	for _, edge := range result.Edges {
		to := basetypes.ToNodeFromID(edge.To)
		if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeReferences {
			continue
		}
		if to.Name != "Second" && to.Name != "MaxInt64" && to.Name != "Sprintf" && to.Name != "Value" {
			continue
		}
		if to.Name == "Second" {
			require.Equal(t, "time", edge.Meta[basetypes.MetaImportPath])
			require.Equal(t, "clock", edge.Meta[basetypes.MetaImportLocalName])
		}
		if to.Name == "MaxInt64" {
			require.Equal(t, "math", edge.Meta[basetypes.MetaImportPath])
			require.Equal(t, "math", edge.Meta[basetypes.MetaImportLocalName])
		}
		facts = append(facts, fmt.Sprintf("%s|%s|%s|%s|%d:%d|%s", owners[edge.From], edge.Kind, to.NodeKind, to.QualName, edge.Line, edge.SourceCol, edge.Origin))
	}
	sort.Strings(facts)
	want := []string{
		"file|references|constant|math.MaxInt64|6:26|ast_inferred",
		"file|references|constant|clock.Second|7:14|ast_inferred",
		"now|reads|constant|clock.Second|8:65|ast_inferred",
		"file|references|constant|clock.Second|9:20|ast_inferred",
		"callback|reads|constant|clock.Second|9:55|ast_inferred",
		"file|references|constant|clock.Second|9:72|ast_inferred",
		"file|references|function|fmt.Sprintf|10:16|ast_inferred",
		"file|references|variable|dep.Value|11:15|ast_inferred",
	}
	sort.Strings(want)
	require.Equal(t, strings.Join(want, "\n"), strings.Join(facts, "\n"))
	assertGoFixtureSemanticContracts(t, result)
}

// TestGoSameLineNestedClosureSelectorsKeepOwners verifies body ownership uses bytes rather than shared lines.
func TestGoSameLineNestedClosureSelectorsKeepOwners(t *testing.T) {
	const source = `package sample
type Alpha struct { Value int }
type Beta struct { Value int }
func consume(int) {}
var callbacks = []any{func(a Alpha) { consume(a.Value); _ = func(b Beta) { b.Value++; consume(b.Value) }; consume(a.Value) }, func(c Beta) { consume(c.Value) }}
`
	result, err := NewGoExtractor().Extract("same-line-literals.go", []byte(source), nil)
	require.NoError(t, err)
	a := goClosureAtText(t, result, source, "func(a")
	b := goClosureAtText(t, result, source, "func(b")
	c := goClosureAtText(t, result, source, "func(c")
	requireGoFixtureEdge(t, result, b.ID, a.ID, basetypes.EdgeMemberOf)
	labels := map[string]string{a.ID: "a", b.ID: "b", c.ID: "c"}
	var facts []string
	for _, edge := range result.Edges {
		if (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) || basetypes.ToNodeFromID(edge.To).Name != "Value" {
			continue
		}
		facts = append(facts, fmt.Sprintf("%s|%s|%s|%d:%d", labels[edge.From], edge.Kind, edge.Meta[basetypes.MetaReceiverType], edge.Line, edge.SourceCol))
	}
	sort.Strings(facts)
	want := []string{"a|reads|Alpha|5:47", "a|reads|Alpha|5:115", "b|reads|Beta|5:76", "b|writes|Beta|5:76", "b|reads|Beta|5:95", "c|reads|Beta|5:150"}
	sort.Strings(want)
	require.Equal(t, strings.Join(want, "\n"), strings.Join(facts, "\n"))
	assertGoFixtureSemanticContracts(t, result)
}

// TestGoSelectorPositionsAndImportShadowing checks multiline anchors and parameters that shadow package aliases.
func TestGoSelectorPositionsAndImportShadowing(t *testing.T) {
	const source = `package sample
import "time"
type Clock struct { Second int }
func consume(int) {}
var read = func(time Clock) int {
 consume(
  time.Second,
 )
 time.Second++
 return time.Second
}
func Runner(time Clock) { _ = func() { consume(time.Second) } }
`
	result, err := NewGoExtractor().Extract("selector-shadow.go", []byte(source), nil)
	require.NoError(t, err)
	closure := goClosureAtText(t, result, source, "func(time")
	captured := goClosureAtText(t, result, source, "func() { consume")
	goFixtureEdgeNamed(t, result, captured.ID, "time", basetypes.EdgeCaptures)
	var facts []string
	for _, edge := range result.Edges {
		if basetypes.ToNodeFromID(edge.To).Name != "Second" || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		require.Equal(t, basetypes.KindField, to.NodeKind)
		require.NotEqual(t, "time", to.PkgName)
		require.Equal(t, "Clock", edge.Meta[basetypes.MetaReceiverType])
		owner := "read"
		if edge.From == captured.ID {
			owner = "captured"
		} else {
			require.Equal(t, closure.ID, edge.From)
		}
		facts = append(facts, fmt.Sprintf("%s|%s|%d:%d", owner, edge.Kind, edge.Line, edge.SourceCol))
	}
	sort.Strings(facts)
	want := []string{"read|reads|7:3", "read|reads|9:2", "read|writes|9:2", "read|reads|10:9", "captured|reads|12:48"}
	sort.Strings(want)
	require.Equal(t, strings.Join(want, "\n"), strings.Join(facts, "\n"))
	assertGoFixtureSemanticContracts(t, result)
}

// TestGoParenthesizedSelectorCalleesDoNotBecomeValueReads checks both imported and object callees.
func TestGoParenthesizedSelectorCalleesDoNotBecomeValueReads(t *testing.T) {
	const source = `package sample
import "time"
type Clock struct{}
func (Clock) Tick() {}
func run(clock Clock) { (time.Now)(); ((clock.Tick))() }
`
	result, err := NewGoExtractor().Extract("selector-callees.go", []byte(source), nil)
	require.NoError(t, err)
	run := goFixtureNode(t, result, basetypes.KindFunction, "run")
	goFixtureEdgeNamed(t, result, run.ID, "Now", basetypes.EdgeCalls)
	goFixtureEdgeNamed(t, result, run.ID, "Tick", basetypes.EdgeCalls)
	for _, edge := range result.Edges {
		name := basetypes.ToNodeFromID(edge.To).Name
		if edge.From == run.ID && (name == "Now" || name == "Tick") {
			require.Equal(t, basetypes.EdgeCalls, edge.Kind)
		}
	}
	assertGoFixtureSemanticContracts(t, result)
}
