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
