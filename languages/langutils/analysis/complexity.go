package analysis

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ComplexityMetrics contains source-level function complexity measurements.
type ComplexityMetrics struct {
	Cyclomatic int
	Cognitive  int
	LoopDepth  int
	Lines      int
}

// Analyze calculates all complexity metrics in one AST traversal.
func Analyze(body *sitter.Node, language string) (ComplexityMetrics, bool) {
	spec, ok := languageSpecs[language]
	if !ok || body == nil {
		return ComplexityMetrics{}, false
	}
	metrics := ComplexityMetrics{Cyclomatic: 1, Lines: int(body.EndPoint().Row-body.StartPoint().Row) + 1}
	walk(body, spec, 0, 0, &metrics)
	return metrics, true
}

func walk(node *sitter.Node, spec complexitySpec, nesting, loopDepth int, metrics *ComplexityMetrics) {
	if node == nil {
		return
	}
	typ := node.Type()
	if spec.skip[typ] {
		return
	}
	if spec.decisions[typ] {
		metrics.Cyclomatic++
		metrics.Cognitive += 1 + nesting
	}
	childNesting := nesting
	if spec.nesting[typ] {
		childNesting++
	}
	childLoopDepth := loopDepth
	if spec.loops[typ] {
		childLoopDepth++
		if childLoopDepth > metrics.LoopDepth {
			metrics.LoopDepth = childLoopDepth
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walk(node.NamedChild(i), spec, childNesting, childLoopDepth, metrics)
	}
}

// Apply stores the canonical complexity metadata on a callable node.
func Apply(node *basetypes.Node, metrics ComplexityMetrics) {
	if node == nil {
		return
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any, 4)
	}
	node.Meta[basetypes.MetaComplexity] = metrics.Cyclomatic
	node.Meta[basetypes.MetaCognitive] = metrics.Cognitive
	node.Meta[basetypes.MetaLoopDepth] = metrics.LoopDepth
	node.Meta[basetypes.MetaLinesOfCode] = metrics.Lines
}
