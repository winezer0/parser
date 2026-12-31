package tsemitter

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestLocationLoopCarriesOnlyMatchingLoopWrites(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	source := []byte("package f\nfunc run() { before(); first(); other(); write(); after(); later() }")
	tree, err := parser.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	nodes := map[string]*sitter.Node{}
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node.Type() == "identifier" {
			nodes[node.Content(source)] = node
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(tree.RootNode())
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo}), nil)
	location := valueflow.Location{OwnerID: "owner", ObjectID: "object", Field: basetypes.ContentStorageField}
	access := func(name string, loc valueflow.Location) LocationAccess {
		return LocationAccess{Node: nodes[name], OwnerID: "owner", Location: loc}
	}
	before := values.Read(access("before", location))
	values.EnterLoop()
	require.True(t, values.HasActiveLoop())
	first := values.Read(access("first", location))
	otherLocation := location
	otherLocation.ObjectID = "other"
	other := values.Read(access("other", otherLocation))
	values.EnterLoop()
	write := values.Write(access("write", location), []string{"input"}, true)
	require.Equal(t, 2, result.NodeByID(write).Meta[basetypes.MetaLoopDepth])
	values.LeaveLoop()
	values.LeaveLoop()
	require.False(t, values.HasActiveLoop())
	values.LeaveLoop()
	values.EnterLoop()
	later := values.Read(access("later", otherLocation))
	laterWrite := values.Write(access("after", location), []string{"laterInput"}, true)
	values.LeaveLoop()
	var carried, wrong bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		if edge.From == laterWrite && edge.To == first {
			wrong = true
		}
		if edge.From != write {
			continue
		}
		if edge.To == first {
			carried = true
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
		}
		wrong = wrong || edge.To == before || edge.To == other || edge.To == later
	}
	require.True(t, carried)
	require.False(t, wrong)
}

func TestLocationLoopBudgetReportsTruncation(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package f"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo}), nil)
	values.EnterLoop()
	access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner"}
	for i := 0; i <= valueflow.DefaultLimits().MaxStates; i++ {
		values.recordLoopRead(fmt.Sprint(i), access)
	}
	require.True(t, result.Quality.Truncated)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
}

func TestLocationLoopReadBudgetReportsTruncation(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package f"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	state, err := valueflow.NewBounded(valueflow.Limits{MaxStates: 10, MaxLocations: 10, MaxValues: 1, MaxPathDepth: 8})
	require.NoError(t, err)
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo}), state)
	access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: valueflow.Location{OwnerID: "owner", ObjectID: "object"}}
	values.EnterLoop()
	values.recordLoopRead(values.ValueNode(access, basetypes.ValueAccessRead), access)
	for _, key := range []string{"a", "b"} {
		location := access.Location
		location.Key = basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: key}
		state.Write(location, []valueflow.Value{{ID: key}}, false)
		values.recordLoopWrite(key, access)
	}
	require.False(t, state.Truncated())
	values.LeaveLoop()
	require.True(t, state.Truncated())
	require.True(t, result.Quality.Truncated)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
}
