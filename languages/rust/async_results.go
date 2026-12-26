package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsitter"
)

// rustAwaitedAsyncBlock recognizes only a directly awaited literal through inert parentheses.
func rustAwaitedAsyncBlock(node *tsitter.Node) *tsitter.Node {
	if node == nil || node.Type() != "await_expression" {
		return nil
	}
	value := node.NamedChild(0)
	for hops := 0; value != nil && hops < 32; hops++ {
		if value.Type() == callsyntax.RustAsyncBlock {
			return value
		}
		if value.Type() != "parenthesized_expression" || value.NamedChildCount() != 1 {
			return nil
		}
		value = value.NamedChild(0)
	}
	return nil
}

// rustAsyncReturnSources reuses returns emitted by the actual delayed body's own analysis.
// Callers consume them only at an explicit await of that exact inline block occurrence.
func rustAsyncReturnSources(edges []*basetypes.Edge, returns []basetypes.ReturnFact, owner string) []string {
	var sources []string
	for _, fact := range returns {
		if fact.Target == owner {
			sources = append(sources, fact.Source)
		}
	}
	for _, edge := range edges {
		if edge.To == owner && (edge.Kind == basetypes.EdgeValueFlow || edge.Kind == basetypes.EdgeReturnsTo) {
			sources = append(sources, edge.From)
		}
	}
	return dedupeRsStrings(sources)
}
