package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

type invalidEdgeHandler struct{}

func (invalidEdgeHandler) Language() string           { return "go" }
func (invalidEdgeHandler) Extensions() []string       { return []string{".go"} }
func (invalidEdgeHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }
func (invalidEdgeHandler) ExtractNodes(_ []byte, em *tsemitter.NodeEmitter, _ *basetypes.HandlerCtx) {
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID,
		To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: "invalid", IsResolved: false},
		Kind: basetypes.EdgeCalls,
		Line: 1,
	}))
}

func TestExtractPipelineRejectsInvalidEdgeContract(t *testing.T) {
	p := NewExtractPipeline(invalidEdgeHandler{})
	_, err := p.Run("invalid.go", []byte("package main\n"), nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "edge semantic contract")
}

type routeEdgeHandler struct {
	from string
}

func (routeEdgeHandler) Language() string           { return "go" }
func (routeEdgeHandler) Extensions() []string       { return []string{".go"} }
func (routeEdgeHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }
func (h routeEdgeHandler) ExtractNodes(_ []byte, em *tsemitter.NodeEmitter, _ *basetypes.HandlerCtx) {
	route := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "/users", FilePath: em.FilePath, IsResolved: true}
	routeNode := em.PrepareNode(&basetypes.Node{
		ID: route.ToNodeID(), Kind: basetypes.KindEvent, Name: route.Name, FilePath: em.FilePath,
		Meta: map[string]any{basetypes.MetaEventKind: basetypes.EventKindRoute},
	})
	em.Result.AddNode(routeNode)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: h.from, To: basetypes.ToNodeFromID(routeNode.ID), Kind: basetypes.EdgeEmits, Line: 1,
	}))
}

func TestExtractPipelineRejectsInvalidRouteOwner(t *testing.T) {
	from := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Router", IsResolved: true}.ToNodeID()
	p := NewExtractPipeline(routeEdgeHandler{from: from})
	_, err := p.Run("invalid.go", []byte("package main\n"), nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "route edge contract")
}

func TestExtractPipelineAllowsUnresolvedRouteOwnerWithoutLocalNode(t *testing.T) {
	from := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "external", IsResolved: false}.ToNodeID()
	p := NewExtractPipeline(routeEdgeHandler{from: from})
	result, err := p.Run("routes.go", []byte("package main\n"), nil)
	require.NoError(t, err)
	require.NotNil(t, result)
}
