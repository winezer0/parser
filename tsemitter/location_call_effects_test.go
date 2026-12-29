package tsemitter

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestOpaqueCallEffects preserves pre-call values and isolates unrelated object content.
func TestOpaqueCallEffects(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package f\nfunc run() { call(object) }"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo})
	values := NewLocationValues(em, nil)
	location := valueflow.Location{OwnerID: "owner", ObjectID: "object", Field: basetypes.ContentStorageField}
	values.State.Write(location, []valueflow.Value{{ID: "prior", Candidate: true}}, true)
	other := location
	other.ObjectID = "other"
	values.State.Write(other, []valueflow.Value{{ID: "isolated"}}, false)
	target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "opaque", Language: basetypes.LanguageGo}
	call := basetypes.CallFact{Caller: "owner", Callee: target.ToNodeID(), CalleeNode: target, CallLine: 2, CallCol: 14}
	values.OpaqueCallEffects(call, []MutableCallArgument{{Position: 1, Access: LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: location}}}, []string{"input"})
	require.Equal(t, []valueflow.Value{{ID: "isolated"}}, values.State.Read(other))
	require.Contains(t, values.State.Read(location), valueflow.Value{ID: "prior", Candidate: true})
	var read string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf {
			read = edge.From
			require.Equal(t, target.ToNodeID(), edge.To)
			require.Equal(t, 1, edge.Meta[basetypes.MetaArgIndex])
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
		}
	}
	require.NotEmpty(t, read)
	require.NotEmpty(t, result.Quality.Diagnostics)
	call.CallLine, call.CallSiteID, call.OccurrenceID = 3, "receiver-site", "receiver-occurrence"
	values.OpaqueCallEffects(call, []MutableCallArgument{{Receiver: true, Access: LocationAccess{Node: tree.RootNode().NamedChild(1), OwnerID: "owner", Location: other}}}, []string{"receiver-input"})
	var receiverWrite *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputReceiver] == true {
			receiverWrite = node
		}
	}
	require.NotNil(t, receiverWrite)
	require.NotContains(t, receiverWrite.Meta, basetypes.MetaOutputArgument)
	require.Equal(t, "receiver-site", receiverWrite.Meta[basetypes.MetaCallSiteID])
	require.Equal(t, "receiver-occurrence", receiverWrite.Meta[basetypes.MetaOccurrenceID])
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf {
			require.NotEqual(t, 0, edge.Meta[basetypes.MetaArgIndex], "receiver reads must not become argument zero")
		}
	}
	var absent *LocationValues
	absent.OpaqueCallEffects(call, nil, nil)
	values.OpaqueCallEffects(basetypes.CallFact{}, nil, nil)
	before := len(result.Edges)
	values.OpaqueCallEffects(call, []MutableCallArgument{{Position: 0}, {Position: 1}}, nil)
	require.Len(t, result.Edges, before)
}

// TestOpaqueCallSummaryRetainsPriorFlow verifies graph provenance remains when one exact location is summarized.
func TestOpaqueCallSummaryRetainsPriorFlow(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package f\nfunc run() { call(object) }"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo})
	values := NewLocationValues(em, nil)
	location := valueflow.Location{OwnerID: "owner", ObjectID: "object", Field: basetypes.ContentStorageField}
	values.State.Write(location, []valueflow.Value{{ID: "prior"}}, false)
	target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "opaque", Language: basetypes.LanguageGo}
	call := basetypes.CallFact{Caller: "owner", Callee: target.ToNodeID(), CalleeNode: target, CallLine: 2, CallCol: 14}
	access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: location}
	values.OpaqueCallEffects(call, []MutableCallArgument{{Position: 1, Access: access, SummarizePriorContents: true}}, []string{"input"})
	state := values.State.Read(location)
	require.Len(t, state, 1)
	require.True(t, state[0].Candidate)
	var read string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf {
			read = edge.From
		}
	}
	require.NotEmpty(t, read)
	var retained, summarized bool
	for _, edge := range result.Edges {
		retained = retained || edge.Kind == basetypes.EdgeValueFlow && edge.From == "prior" && edge.To == read
		summarized = summarized || edge.Kind == basetypes.EdgeValueFlow && edge.From == read && edge.To == state[0].ID
	}
	require.True(t, retained, "prior value must reach the pre-call content read")
	require.True(t, summarized, "the pre-call content read must reach the candidate summary")
}

func TestOpaqueCallEffectsDoesNotTreatCallableIdentityAsContent(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package f\nfunc run() { call(object) }"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	em := NewNodeEmitter(NodeEmitterConfig{Result: result, FilePath: "f.go", Language: basetypes.LanguageGo})
	values := NewLocationValues(em, nil)
	location := valueflow.Location{OwnerID: "owner", ObjectID: "object", Field: basetypes.ContentStorageField}
	callable := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "callback", Language: basetypes.LanguageGo, IsResolved: true})
	call := basetypes.CallFact{Caller: "owner", Callee: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "opaque", Language: basetypes.LanguageGo}.ToNodeID(),
		CalleeNode: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "opaque", Language: basetypes.LanguageGo}, CallLine: 2, CallCol: 14}
	values.OpaqueCallEffects(call, []MutableCallArgument{{Position: 1, Access: LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: location}}}, []string{"content", callable})

	var output string
	for _, node := range result.Nodes {
		if node.Name == "$access_value" {
			output = node.ID
		}
	}
	require.NotEmpty(t, output)
	var contentRetained, callableExcluded bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow || edge.To != output {
			continue
		}
		contentRetained = contentRetained || edge.From == "content"
		callableExcluded = callableExcluded || edge.From == callable
	}
	require.True(t, contentRetained, "ordinary content remains a possible opaque-call dependency")
	require.False(t, callableExcluded, "callable identity is not content passed through an opaque output")
}
