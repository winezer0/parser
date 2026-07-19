package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// buildPyShape 遍历 class_definition 的 body 节点，提取带类型注解的类属性为 Shape
// 返回 nil 表示类定义无效或无带类型注解的属性
func buildPyShape(classNode *sitter.Node, src []byte) *basetypes.Shape {
	if classNode == nil {
		return nil
	}
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return nil
	}

	var fields []basetypes.ShapeField
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil {
			continue
		}
		// expression_statement: x: int = 10 或 x: int
		// decorated_definition: 被装饰的方法，跳过
		if child.Type() == "decorated_definition" {
			continue
		}
		// function_definition: def xxx(...)，跳过
		if child.Type() == "function_definition" {
			continue
		}
		// 看 expression_statement / assignment
		if child.Type() != "expression_statement" && child.Type() != "assignment" {
			continue
		}
		sf := extractPyTypedField(child, src)
		if sf.Name != "" {
			fields = append(fields, sf)
		}
	}

	if len(fields) == 0 {
		return nil
	}
	return &basetypes.Shape{Kind: "class", Fields: fields}
}

// extractPyTypedField 从带类型注解的赋值/表达式语句中提取字段信息
// Python 类属性形态: `name: type` 或 `name: type = default`
// tree-sitter: expression_statement → assignment
//
//	assignment: left=identifier, type=type_annotation, right=...
func extractPyTypedField(node *sitter.Node, src []byte) basetypes.ShapeField {
	var sf basetypes.ShapeField

	// 找 assignment 子节点
	var assign *sitter.Node
	if node.Type() == "assignment" {
		assign = node
	} else {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "assignment" {
				assign = c
				break
			}
		}
	}
	if assign == nil {
		return sf
	}

	// 提取 name
	left := assign.ChildByFieldName("left")
	if left == nil || left.Type() != "identifier" {
		return sf
	}
	rawName := left.Content(src)
	if rawName == "" || strings.HasPrefix(rawName, "_") {
		return sf
	}
	sf.Name = rawName

	// 提取类型注解
	annot := assign.ChildByFieldName("type")
	if annot != nil {
		typeText := strings.TrimSpace(annot.Content(src))
		sf.Type = strings.TrimSpace(strings.TrimPrefix(typeText, ":"))
	}

	// 提取默认值：有默认值 → 非必须
	right := assign.ChildByFieldName("right")
	sf.Required = (right == nil)

	// 检测 repeated: List[X] 或 Optional[List[X]]
	if strings.HasPrefix(sf.Type, "List[") || strings.HasPrefix(sf.Type, "list[") ||
		strings.HasPrefix(sf.Type, "Sequence[") || strings.HasPrefix(sf.Type, "Optional[List[") {
		sf.Repeated = true
		// Unwrap List[X] → X
		sf.Type = unwrapPyGenericArg(sf.Type)
	}

	// 检测 Optional[X] → X, marked optional
	if strings.HasPrefix(sf.Type, "Optional[") {
		sf.Required = false
		sf.Type = unwrapPyGenericArg(sf.Type)
	}
	if strings.HasSuffix(sf.Type, "| None") {
		sf.Required = false
		sf.Type = strings.TrimSuffix(sf.Type, "| None")
	}

	return sf
}

// unwrapPyGenericArg 去除泛型包装：List[X] → X, Optional[X] → X
func unwrapPyGenericArg(typ string) string {
	bracket := strings.IndexByte(typ, '[')
	if bracket < 0 {
		return typ
	}
	lastBracket := strings.LastIndexByte(typ, ']')
	if lastBracket < bracket {
		return typ
	}
	inner := strings.TrimSpace(typ[bracket+1 : lastBracket])
	// 处理 Optional[List[X]]：递归展开最外层 Optional
	if strings.HasPrefix(inner, "List[") {
		return unwrapPyGenericArg(inner)
	}
	return inner
}
