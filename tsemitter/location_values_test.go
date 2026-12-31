package tsemitter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestLocationValuePathsUseNativeEndpoints preserves materialized IDs and reports missing targets.
func TestLocationValuePathsUseNativeEndpoints(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "value.go", Language: basetypes.LanguageGo, Result: result})
	values := NewLocationValues(emitter, nil)
	add := func(kind basetypes.NodeKind, name string) string {
		node := &basetypes.Node{Kind: kind, Name: name, FilePath: emitter.FilePath, Language: emitter.Language}
		node.ID = node.IdentityTarget().NativeNodeID()
		return result.AddNode(node)
	}
	input := add(basetypes.KindParam, "input")
	callback := add(basetypes.KindFunction, "callback")
	require.Equal(t, []string{input}, opaqueCallContentInputs(result, []string{input, callback}))

	access := LocationAccess{OwnerID: callback}
	values.Emit(input, callback, access, basetypes.ValueBinding{})
	require.Len(t, result.Edges, 1)
	require.Equal(t, callback, result.Edges[0].To)
	require.False(t, result.Edges[0].HasUnresolvedTarget())

	missing := (basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "missing", IsResolved: true}).NativeNodeID()
	values.Emit(input, missing, access, basetypes.ValueBinding{})
	require.Len(t, result.Edges, 1)
	require.Equal(t, []basetypes.StageDiagnostic{{Code: basetypes.GapOpaqueValueFlow, FilePath: emitter.FilePath, Symbol: callback, NodeID: missing, Count: 1}}, result.Quality.Diagnostics)
}

// TestLocationDerivationUsesDeclarationFacts checks equivalent legacy and native inputs.
func TestLocationDerivationUsesDeclarationFacts(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package sample\nfunc run() {}"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	var anchors []map[string]string
	for _, native := range []bool{false, true} {
		result := &basetypes.ExtractionResult{}
		emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "sample.go", Language: basetypes.LanguageGo, Result: result})
		add := func(kind basetypes.NodeKind, name string) string {
			node := &basetypes.Node{Kind: kind, Name: name, FilePath: emitter.FilePath, Language: emitter.Language}
			if native {
				node.ID = node.IdentityTarget().NativeNodeID()
			} else {
				node.InitNodeID()
			}
			return result.AddNode(node)
		}
		owner := add(basetypes.KindFunction, "run")
		binding := add(basetypes.KindLocal, "value")
		other := add(basetypes.KindLocal, "other")
		values := NewLocationValues(emitter, nil)
		values.BindObject(binding, "", owner, tree.RootNode())
		values.BindObject(other, "", owner, tree.RootNode())
		first, second := result.NodeByID(values.ObjectID(binding)), result.NodeByID(values.ObjectID(other))
		require.NotEqual(t, first.ID, second.ID)
		access := LocationAccess{OwnerID: owner, Node: tree.RootNode(), Location: valueflow.Location{ObjectID: first.ID, OwnerID: owner}}
		read := result.NodeByID(values.ValueNode(access, basetypes.ValueAccessRead))
		require.NotEqual(t, read.ID, values.ValueNode(access, basetypes.ValueAccessWrite))
		require.Equal(t, first.ID, read.Meta[basetypes.MetaMemoryLocation])
		anchors = append(anchors, map[string]string{"allocation": first.QualName, "other": second.QualName, "read": read.QualName})
	}
	require.Equal(t, anchors[0], anchors[1])
}

// TestPossibleResultObject preserves weak writes and isolates unrelated objects.
func TestPossibleResultObject(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package sample\nfunc run() {}"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "possible.go", Language: basetypes.LanguageGo, Result: &basetypes.ExtractionResult{}}), nil)
	access := LocationAccess{Node: tree.RootNode()}
	values.BindObject("receiver", "", "owner", access.Node)
	receiver := values.ObjectID("receiver")
	location := valueflow.Location{ObjectID: receiver, OwnerID: "owner", Field: "value"}
	values.State.Write(location, []valueflow.Value{{ID: "before"}}, false)
	values.BindPossibleObject("result", "receiver", "owner", access)
	result := values.ObjectID("result")
	require.NotEqual(t, receiver, result)
	require.ElementsMatch(t, []string{receiver, result}, values.State.PossibleObjects("owner", result))
	location.ObjectID = result
	values.State.Write(location, []valueflow.Value{{ID: "after"}}, false)
	location.ObjectID = receiver
	require.ElementsMatch(t, []valueflow.Value{{ID: "before", Candidate: true}, {ID: "after", Candidate: true}}, values.State.Read(location))
	location.ObjectID = "unrelated"
	require.Empty(t, values.State.Read(location))
	values.BindPossibleObject("ignored", "receiver", "owner", LocationAccess{})
	require.Equal(t, "ignored", values.ObjectID("ignored"))
	values.BindPossibleObject("", "receiver", "owner", access)
	values.BindPossibleObject("unknown", "", "owner", access)
	require.Empty(t, values.State.PossibleObjects("owner", values.ObjectID("unknown")))
}

// TestConditionalCopyObject preserves previous values while isolating later source mutations.
func TestConditionalCopyObject(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package sample\nfunc run() { value := 1 }"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "copy.go", Language: basetypes.LanguageGo, Result: result}), nil)
	location := valueflow.Location{ObjectID: "source", OwnerID: "owner", Field: "value"}
	values.State.Write(location, []valueflow.Value{{ID: "original"}}, false)
	previous := location
	previous.ObjectID = "target"
	values.State.Write(previous, []valueflow.Value{{ID: "previous"}}, false)
	values.BindCopyObject("target", "source", "owner", LocationAccess{Node: tree.RootNode(), Conditional: true})
	values.State.Write(location, []valueflow.Value{{ID: "later"}}, false)
	copyLocation := location
	copyLocation.ObjectID = values.ObjectID("target")
	require.Equal(t, []valueflow.Value{{ID: "original", Candidate: true}, {ID: "previous", Candidate: true}}, values.State.Read(copyLocation))
	require.Empty(t, values.State.PossibleObjects("owner", "source"))
	values.BindCopyObject("ignored", "source", "owner", LocationAccess{})
	require.Equal(t, "ignored", values.ObjectID("ignored"))
}

// TestLocationValues exercises actual operation nodes, strong kills and explicit uncertainty.
func TestLocationValues(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(context.Background(), nil, []byte("package sample\nfunc run() { value := 1 }"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "flow.go", Language: basetypes.LanguageGo, Result: result})
	values := NewLocationValues(emitter, nil)
	access := LocationAccess{Node: tree.RootNode(), Location: valueflow.Location{ObjectID: "object", OwnerID: "owner", Field: "value"}, OwnerID: "owner"}
	values.BindObject("object", "", "owner", access.Node)
	for _, node := range result.Nodes {
		require.Equal(t, basetypes.SourceLineFromTreeSitterRow(access.Node.EndPoint().Row), node.EndLine)
		require.Equal(t, basetypes.SourceColumnFromTreeSitterColumn(access.Node.EndPoint().Column), node.EndCol)
	}
	require.NotEqual(t, "object", values.ObjectID("object"))
	values.BindObject("alias", "object", "owner", access.Node)
	require.Equal(t, values.ObjectID("object"), values.ObjectID("alias"))
	values.BindObject("ignored", "object", "owner", nil)
	require.Equal(t, "ignored", values.ObjectID("ignored"))
	source := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: "input", FilePath: "flow.go", StartLine: 2, IsResolved: true}.ToNodeID()
	write := values.Write(access, []string{source}, false)
	read := values.Read(access)
	require.Len(t, result.Edges, 2)
	require.Equal(t, source, result.Edges[0].From)
	require.Equal(t, write, result.Edges[0].To)
	require.Equal(t, write, result.Edges[1].From)
	require.Equal(t, read, result.Edges[1].To)
	require.Equal(t, basetypes.ValueProofVerified, result.Edges[1].Meta[basetypes.MetaValueProof])
	values.Emit("", read, access, basetypes.ValueBinding{})
	require.Len(t, result.Edges, 2)
	for _, test := range []struct {
		name        string
		location    valueflow.Location
		conditional bool
		assumption  string
	}{
		{"conditional", access.Location, true, basetypes.ValueAssumptionControlFlow},
		{"alias", valueflow.Location{ObjectID: "object", OwnerID: "owner", Field: "value", AliasGroup: "aliases"}, false, basetypes.ValueAssumptionMayAlias},
		{"unknown key", valueflow.Location{ObjectID: "object", OwnerID: "owner"}, false, basetypes.ValueAssumptionUnknownKey},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := access
			input.Location, input.Conditional = test.location, test.conditional
			binding := values.binding(input, basetypes.ValueAccessWrite, false)
			require.True(t, binding.Candidate)
			require.Equal(t, test.assumption, binding.Assumption)
		})
	}
	parameter := access
	parameter.Location.ObjectID = source
	values.Read(parameter)
	require.True(t, basetypes.IsCandidateValueEdge(result.Edges[len(result.Edges)-1]))
	values.BindConditionalObject("joined", "alias", "owner", LocationAccess{Node: access.Node, Conditional: true, Location: valueflow.Location{ObjectID: "other-object"}})
	joined := access
	joined.Node = tree.RootNode().NamedChild(1)
	joined.Location.ObjectID = values.ObjectID("joined")
	joinedID := values.ValueNode(joined, basetypes.ValueAccessRead)
	joinedNode := result.NodeByID(joinedID)
	require.Equal(t, basetypes.ValueProofCandidate, joinedNode.Meta[basetypes.MetaValueProof])
	require.Len(t, basetypes.ValuePossibleObjects(joinedNode.Meta), 2)
	values.BindConditionalObject("fallback", "joined", "owner", LocationAccess{Node: access.Node, Conditional: true})
	require.Len(t, values.State.PossibleObjects("owner", values.ObjectID("fallback")), 3)
	bounded, err := valueflow.NewBounded(valueflow.Limits{MaxStates: 1, MaxLocations: 1, MaxValues: 1, MaxPathDepth: 1})
	require.NoError(t, err)
	limited := NewLocationValues(emitter, bounded)
	limited.Write(access, nil, false)
	access.Location.Field = "other"
	limited.Write(access, nil, false)
	limited.ReportBudget(access)
	require.True(t, result.Quality.Truncated)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
}

// TestRepeatedMissingReadKeepsOneOriginalLoss retains evidence while avoiding traversal-count inflation.
func TestRepeatedMissingReadKeepsOneOriginalLoss(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("package sample\nfunc run() {}"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "missing.go", Language: basetypes.LanguageGo, Result: result}), nil)
	access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: valueflow.Location{ObjectID: "object", OwnerID: "owner", Field: "field"}}
	id := values.Read(access)
	values.Read(access)
	values.Read(access)
	// A second traversal adapter still belongs to the same file extraction.
	NewLocationValues(values.emitter, nil).Read(access)
	require.Equal(t, []basetypes.StageDiagnostic{{Code: basetypes.GapValueDefinitionMissing, FilePath: "missing.go", Symbol: "owner", NodeID: id, Line: 1, Column: 1, Count: 1}}, result.Quality.Diagnostics)
	otherResult := &basetypes.ExtractionResult{}
	other := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "missing.go", Language: basetypes.LanguageGo, Result: otherResult}), nil)
	other.Read(access)
	require.Equal(t, result.Quality.Diagnostics, otherResult.Quality.Diagnostics, "separate extractions must retain their own loss")
	otherPosition := access
	otherPosition.Node = tree.RootNode().NamedChild(1)
	otherPositionID := NewLocationValues(values.emitter, nil).Read(otherPosition)
	require.NotEqual(t, id, otherPositionID)
	otherAccess := access
	otherAccess.OwnerID = "other-owner"
	otherAccess.Location.OwnerID = "other-owner"
	otherAccessID := NewLocationValues(values.emitter, nil).Read(otherAccess)
	require.Equal(t, []basetypes.StageDiagnostic{
		{Code: basetypes.GapValueDefinitionMissing, FilePath: "missing.go", Symbol: "owner", NodeID: id, Line: 1, Column: 1, Count: 1},
		{Code: basetypes.GapValueDefinitionMissing, FilePath: "missing.go", Symbol: "owner", NodeID: otherPositionID, Line: 2, Column: 1, Count: 1},
		{Code: basetypes.GapValueDefinitionMissing, FilePath: "missing.go", Symbol: "other-owner", NodeID: otherAccessID, Line: 1, Column: 1, Count: 1},
	}, result.Quality.Diagnostics, "different positions and owners must retain independent losses")
	// A later write must still be processed; memoizing the missing read would lose its reaching definition.
	write := values.Write(access, nil, false)
	require.Equal(t, id, values.Read(access))
	var flows []string
	for _, edge := range result.Edges {
		flows = append(flows, edge.From+" -> "+edge.To)
	}
	require.Equal(t, []string{write + " -> " + id}, flows)
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
	require.Len(t, result.Quality.Diagnostics, 3)
}
