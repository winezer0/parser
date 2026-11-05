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

// TestLocationInitializers checks concrete initializer positions and conservative spread/computed writes.
func TestLocationInitializers(t *testing.T) {
	for _, test := range []struct {
		name, literal, read string
		reaches, candidate  bool
	}{
		{"property", "({value: input})", "box.value", true, false},
		{"empty key", "({'': input})", "box['']", true, false},
		{"shorthand", "({input})", "box.input", true, false},
		{"different key", "({value: input})", "box.other", false, false},
		{"computed", "({[key]: input})", "box.value", true, true},
		{"object spread", "({...input})", "box.value", true, true},
		{"array", "[input]", "box[0]", true, false},
		{"hole", "[, input]", "box[1]", true, false},
		{"hole distinct", "[, input]", "box[0]", false, false},
		{"array comment", "[/* note */ input]", "box[0]", true, false},
		{"array spread", "[...input]", "box[2]", true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(jsgrammar.GetLanguage()))
			source := []byte(test.literal + ";" + test.read + ";")
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			literal := tree.RootNode().NamedChild(0).NamedChild(0)
			if literal.Type() == "parenthesized_expression" {
				literal = literal.NamedChild(0)
			}
			result := &basetypes.ExtractionResult{}
			emitter := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "literal.js", Language: basetypes.LanguageJavaScript, Result: result})
			flow := jsts.NewLocationFlow(jsts.LocationFlowConfig{Emitter: emitter, Owner: "owner", Source: source,
				Resolve: func(name string) []string { return []string{name} },
				Sources: func(*tsitter.Node) []string { return []string{"input"} }})
			flow.Bind("box", literal, false)
			values, ok := flow.Read(tree.RootNode().NamedChild(1).NamedChild(0), false)
			require.True(t, ok)
			require.Len(t, values, 1)
			var reaches bool
			for _, edge := range result.Edges {
				if edge.To != values[0] {
					continue
				}
				reaches = true
				require.Equal(t, test.candidate, basetypes.IsCandidateValueEdge(edge))
			}
			require.Equal(t, test.reaches, reaches)
		})
	}
}
