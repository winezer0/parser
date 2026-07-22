package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// StampFunctionMetrics adds complexity metrics to function nodes
func StampFunctionMetrics(node *basetypes.Node, body *sitter.Node, lang string) {
	if node == nil || body == nil {
		return
	}
	cyc := GoComplexity(body)
	cognitive := GoCognitiveComplexity(body)
	lines := int(body.EndPoint().Row) - int(body.StartPoint().Row)
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[basetypes.MetaCyclomaticComplexity] = cyc
	node.Meta[basetypes.MetaCognitiveComplexity] = cognitive
	node.Meta[basetypes.MetaLinesOfCode] = lines
}

// GoComplexity calculates the cyclomatic complexity of a Go function
func GoComplexity(body *sitter.Node) int {
	if body == nil {
		return 0
	}
	score := 1
	walkGoComplexity(body, &score)
	return score
}

// GoCognitiveComplexity calculates the cognitive complexity of a Go function
func GoCognitiveComplexity(body *sitter.Node) int {
	if body == nil {
		return 0
	}
	return GoComplexity(body) // Simplified implementation
}

// walkGoComplexity traverses AST to calculate cyclomatic complexity
// Note: binary_expression operator (requires src argument) is not checked, only control flow branches are evaluated
func walkGoComplexity(n *sitter.Node, score *int) {
	if n == nil {
		return
	}
	switch n.Type() {
	case "if_statement", "for_statement", "switch_statement",
		"type_switch_statement", "select_statement":
		*score++
	case "case_clause", "communication_clause":
		*score++
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		walkGoComplexity(n.NamedChild(i), score)
	}
}
