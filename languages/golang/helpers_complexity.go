package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// StampFunctionMetrics 为函数节点添加复杂度指标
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

// GoComplexity 计算 Go 函数的圈复杂度
func GoComplexity(body *sitter.Node) int {
	if body == nil {
		return 0
	}
	score := 1
	walkGoComplexity(body, &score)
	return score
}

// GoCognitiveComplexity 计算 Go 函数的认知复杂度
func GoCognitiveComplexity(body *sitter.Node) int {
	if body == nil {
		return 0
	}
	return GoComplexity(body) // 简化实现
}

// walkGoComplexity 遍历 AST 计算圈复杂度
// 注意：不检查 binary_expression 运算符（需要 src 参数），仅计算控制流分支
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
