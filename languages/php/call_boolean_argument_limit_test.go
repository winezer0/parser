package php

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
	phpgrammar "github.com/winezer0/parser/tsitter/php"
)

func TestPHPBooleanArgumentEvidenceLimit(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpgrammar.GetLanguage()))
	source := []byte("<?php f(" + strings.Repeat("true,", phpCallArgumentEvidenceLimit) + "true);")
	tree, err := parser.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	var call *sitter.Node
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node.Type() == "function_call_expression" {
			call = node
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(tree.RootNode())
	require.NotNil(t, call)
	meta := map[string]any{}
	stampPhpBooleanArguments(meta, call, source)
	stampPhpSymbolArguments(meta, call, source, nil)
	_, exists := meta[basetypes.MetaCallBooleanArguments]
	require.False(t, exists)
	_, exists = meta[basetypes.MetaCallSymbolArguments]
	require.False(t, exists)
}
