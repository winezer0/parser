package jsts_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	jsgrammar "github.com/winezer0/parser/tsitter/javascript"
)

// TestConditionalReferenceRetainsPreviousObject guards a branch that may not execute.
func TestConditionalReferenceRetainsPreviousObject(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(jsgrammar.GetLanguage()))
	source := []byte("first.value;second;first.value;")
	tree, err := parser.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	result := &basetypes.ExtractionResult{}
	emitter := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "flow.js", Language: basetypes.LanguageJavaScript, Result: result})
	flow := jsts.NewLocationFlow(jsts.LocationFlowConfig{Emitter: emitter, Owner: "owner", Source: source, Resolve: func(name string) []string { return []string{name} }})
	require.True(t, flow.Write(root.NamedChild(0).NamedChild(0), []string{"input"}, false))
	flow.Bind("first", root.NamedChild(1).NamedChild(0), true)
	values, ok := flow.Read(root.NamedChild(2).NamedChild(0), false)
	require.True(t, ok)
	var reaching []*basetypes.Edge
	for _, edge := range result.Edges {
		if edge.To == values[0] {
			reaching = append(reaching, edge)
		}
	}
	require.Len(t, reaching, 1, "the branch may leave first bound to its prior object")
	require.True(t, basetypes.IsCandidateValueEdge(reaching[0]))
}

// TestLocationFlow checks lexical aliasing, key coercion, strong kills and uncertain updates.
func TestLocationFlow(t *testing.T) {
	for _, test := range []struct {
		name, write, read                      string
		alias, conditional, candidate, reaches bool
	}{
		{"same member", "box.value", "box.value", false, false, false, true},
		{"distinct member", "box.value", "box.other", false, false, false, false},
		{"numeric coercion", "box[1]", "box['1']", false, false, false, true},
		{"unknown key", "box[key]", "box.value", false, false, true, true},
		{"alias", "box.value", "alias.value", true, false, false, true},
		{"conditional", "box.value", "box.value", false, true, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(jsgrammar.GetLanguage()))
			source := []byte(test.write + ";" + test.read + ";box;")
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			root := tree.RootNode()
			write := root.NamedChild(0).NamedChild(0)
			read := root.NamedChild(1).NamedChild(0)
			identifier := root.NamedChild(2).NamedChild(0)
			result := &basetypes.ExtractionResult{}
			emitter := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "flow.js", Language: basetypes.LanguageJavaScript, Result: result})
			flow := jsts.NewLocationFlow(jsts.LocationFlowConfig{Emitter: emitter, Owner: "owner", Source: source, Resolve: func(name string) []string { return []string{name} }})
			flow.Bind("box", nil, false)
			if test.alias {
				flow.Bind("alias", identifier, false)
			}
			require.True(t, flow.Write(write, []string{"input"}, test.conditional))
			values, ok := flow.Read(read, false)
			require.True(t, ok)
			require.Len(t, values, 1)
			var reaches bool
			for _, edge := range result.Edges {
				if edge.To == values[0] {
					reaches = true
					require.Equal(t, test.candidate, basetypes.IsCandidateValueEdge(edge))
				}
			}
			require.Equal(t, test.reaches, reaches)
			require.False(t, flow.Write(identifier, nil, false))
			_, ok = flow.Read(nil, false)
			require.False(t, ok)
			require.False(t, jsts.IsConditionalValueFlow(nil))
		})
	}
}
