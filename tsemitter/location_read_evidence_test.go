package tsemitter

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestReadEvidenceRefinement removes stale verified duplicates without changing another read occurrence.
func TestReadEvidenceRefinement(t *testing.T) {
	source := []byte("package sample\nfunc run() {}")
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	result := &basetypes.ExtractionResult{}
	values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "read.go", Language: basetypes.LanguageGo, Result: result}), nil)
	access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: valueflow.Location{ObjectID: "object", OwnerID: "owner", Field: "field"}}
	parameter := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: "input", FilePath: "read.go", StartLine: 2, IsResolved: true}.ToNodeID()
	values.Write(access, []string{parameter}, false)
	read := values.Read(access)
	require.Equal(t, basetypes.ValueProofVerified, result.Edges[1].Meta[basetypes.MetaValueProof])
	access.Assumption = basetypes.ValueAssumptionOpaqueOutput
	require.Equal(t, read, values.Read(access))
	require.Equal(t, read, values.Read(access))
	require.Len(t, result.Edges, 2)
	require.True(t, basetypes.IsCandidateValueEdge(result.Edges[1]))
	require.Equal(t, access.Assumption, result.Edges[1].Meta[basetypes.MetaValueAssumption])
	access.Node, access.Assumption = tree.RootNode().NamedChild(1), ""
	require.NotEqual(t, read, values.Read(access))
	require.Len(t, result.Edges, 3)
	require.Equal(t, basetypes.ValueProofVerified, result.Edges[2].Meta[basetypes.MetaValueProof])
}
