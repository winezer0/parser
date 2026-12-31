package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
)

// TestCallableFallbackRespectsLocalOccupancy covers both file-local promotion passes.
func TestCallableFallbackRespectsLocalOccupancy(t *testing.T) {
	for _, kind := range []string{basetypes.LexicalVariable, basetypes.LexicalParameter, basetypes.LexicalFunction} {
		for _, resolve := range []struct {
			name string
			run  func(*tsemitter.NodeEmitter)
		}{{"symbol", ResolveFileSymbolEndpoints}, {"pipeline", func(em *tsemitter.NodeEmitter) {
			ResolveFileSymbolEndpoints(em)
			ResolveFileCallableEndpoints(em)
		}}} {
			t.Run(kind+"/"+resolve.name, func(t *testing.T) {
				at := basetypes.LexicalPosition{Line: 1, Column: 1}
				builder := lexical.NewBuilder(at, basetypes.LexicalPosition{Line: 10, Column: 1})
				builder.AddBinding(basetypes.LexicalBindingFact{Name: "run", Kind: kind, ScopeID: 1,
					Declaration: at, VisibleFrom: at, InitializedAt: &at, Stable: true})
				query, err := lexical.New(builder.Snapshot)
				require.NoError(t, err)
				candidate := &basetypes.Node{Kind: basetypes.KindFunction, Name: "run", FilePath: "caller.rs", StartLine: 1, StartCol: 1, Language: basetypes.LanguageRust}
				candidate.InitNodeID()
				target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", Language: basetypes.LanguageRust}.InitToNodeID()
				edge := &basetypes.Edge{Kind: basetypes.EdgeCalls, From: "caller", To: target, SourceFile: "caller.rs", Line: 5, SourceCol: 1,
					Meta: map[string]any{basetypes.MetaLexicalName: "run", basetypes.MetaLexicalState: basetypes.LexicalBound}}
				result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{candidate}, Edges: []*basetypes.Edge{edge}, LexicalIndex: query}
				resolve.run(&tsemitter.NodeEmitter{FilePath: "caller.rs", Language: basetypes.LanguageRust, Result: result})
				if kind == basetypes.LexicalFunction {
					require.Equal(t, candidate.ID, edge.To)
				} else {
					require.Equal(t, target, edge.To)
				}
			})
		}
	}
}
