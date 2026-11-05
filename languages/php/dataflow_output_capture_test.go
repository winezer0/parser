package php

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	phpts "github.com/winezer0/parser/tsitter/php"
)

func TestPHPPossibleOutputCapture(t *testing.T) {
	const source = `<?php
function run($input) {
    $early = ob_get_contents();
    unknown_emitter($input);
    $captured = ob_get_clean();
    return $captured;
}

function unrelated($input) {
    unknown_emitter($input);
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("capture.php", []byte(source), nil)
			require.NoError(t, err)
			var write, read string
			for _, node := range result.Nodes {
				owner, _ := node.Meta[basetypes.MetaCallerCallable].(string)
				storage, _ := node.Meta[basetypes.MetaMemoryLocation].(string)
				if owner == "" || basetypes.ToNodeFromID(storage).Name != phpOutputStorageName {
					continue
				}
				if node.StartLine == 4 && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessWrite {
					write = node.ID
				}
				if node.StartLine == 5 && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
					read = node.ID
				}
				require.NotEqual(t, 9, node.StartLine, "other callable must not acquire capture state")
			}
			require.NotEmpty(t, write)
			require.NotEmpty(t, read)
			var input, captured, early bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
					continue
				}
				input = input || edge.To == write && basetypes.ToNodeFromID(edge.From).Name == "input"
				captured = captured || edge.From == read && basetypes.ToNodeFromID(edge.To).Name == "captured"
				early = early || edge.From == write && edge.Line == 3
			}
			require.True(t, input)
			require.True(t, captured)
			require.False(t, early)
		})
	}
}

func TestPHPOutputBudgetRetainsPriorSummary(t *testing.T) {
	parser := sitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php one(); two();"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	var calls []*sitter.Node
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node.Type() == "function_call_expression" {
			calls = append(calls, node)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(tree.RootNode())
	require.Len(t, calls, 2)
	result := &basetypes.ExtractionResult{}
	w := &phpFlowWalker{ownerID: "owner", filePath: "capture.php", mode: phpFlowFull, outputCapture: true,
		em: tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: "capture.php", Language: basetypes.LanguagePHP})}
	w.recordPhpPossibleOutput(calls[0], []string{"old"})
	first := w.locationValues().State.Read(w.phpOutputLocation(calls[0]).Location)[0].ID
	inputs := make([]string, valueflow.DefaultLimits().MaxStates+1)
	for i := range inputs {
		inputs[i] = fmt.Sprintf("input-%04d", i)
	}
	w.recordPhpPossibleOutput(calls[1], inputs)
	last := w.locationValues().State.Read(w.phpOutputLocation(calls[1]).Location)
	require.Len(t, last, 1)
	require.True(t, result.Quality.Truncated)
	var gap, priorRead, retained bool
	for _, diagnostic := range result.Quality.Diagnostics {
		gap = gap || diagnostic.Code == basetypes.GapValueBindingBudget
	}
	var read string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == first && edge.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
			read = edge.To
			priorRead = true
		}
	}
	for _, edge := range result.Edges {
		retained = retained || edge.Kind == basetypes.EdgeValueFlow && edge.From == read && edge.To == last[0].ID
	}
	require.True(t, gap)
	require.True(t, priorRead)
	require.True(t, retained)
}
