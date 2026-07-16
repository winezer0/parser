package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsDeferredCall struct {
	name     string
	receiver string
	line     int
	isMember bool
	isNew    bool
	expr     *sitter.Node
	argCount *int
}

type jsDeferredVar struct {
	name    string
	defNode *sitter.Node
	line    int
	endLine int
}


// findJSClassNodeInAST 从 AST 根节点查找指定名称的 class_declaration 节点。
// 返回节点指针、起始行（0基）、起始列（0基）、节点种类（KindType）。
func findJSClassNodeInAST(root *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || name == "" {
		return nil, 0, 0, ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || child.Type() != "class_declaration" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode != nil && nameNode.Content(src) == name {
			return child, int(child.StartPoint().Row), int(child.StartPoint().Column), basetypes.KindType
		}
	}
	return nil, 0, 0, ""
}

// findJSClassOwnerID 联合查找类型节点：优先从已发射节点查找，失败则创建未解析目标。
// 返回 ToNode，调用方根据 IsResolved 选择正确的发射方式。
func findJSClassOwnerID(em *basetypes.NodeEmitter, root *sitter.Node, className string, src []byte) basetypes.ToNode {
	// 1. 优先从已发射节点查找（处理嵌套类等复杂场景）
	if typeID := em.FindNodeID(basetypes.KindType, className); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	// 2. 回退：创建未解析目标，由后续 resolver 延迟解析
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: className, IsResolved: false}
}

func findEnclosingJSContainer(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	current := node.Parent()
	for current != nil {
		switch current.Type() {
		case "class_declaration":
			nameNode := current.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
		}
		current = current.Parent()
	}
	return ""
}

func appendJSCall(calls []jsDeferredCall, m prequery.QueryResult) []jsDeferredCall {
	if m.Captures["callm.expr"] != nil {
		expr := m.Captures["callm.expr"]
		return append(calls, jsDeferredCall{
			name:     m.Captures["callm.method"].Text,
			receiver: m.Captures["callm.receiver"].Text,
			line:     expr.StartLine + 1,
			isMember: true,
			expr:     expr.Node,
			argCount: jsCallArgCount(expr.Node),
		})
	}
	if m.Captures["call.expr"] != nil {
		expr := m.Captures["call.expr"]
		return append(calls, jsDeferredCall{
			name:     m.Captures["call.name"].Text,
			line:     expr.StartLine + 1,
			argCount: jsCallArgCount(expr.Node),
		})
	}
	return calls
}

func collectCallsInSubtree(node *sitter.Node, src []byte, calls *[]jsDeferredCall) {
	if node == nil {
		return
	}
	if node.Type() == "new_expression" {
		ctor := node.ChildByFieldName("constructor")
		if ctor != nil {
			*calls = append(*calls, jsDeferredCall{
				name:     ctor.Content(src),
				line:     int(node.StartPoint().Row) + 1,
				isNew:    true,
				expr:     node,
				argCount: jsCallArgCount(node),
			})
		}
		return
	}
	if node.Type() == "call_expression" {
		fn := node.ChildByFieldName("function")
		if fn != nil {
			if fn.Type() == "identifier" {
				*calls = append(*calls, jsDeferredCall{name: fn.Content(src), line: int(node.StartPoint().Row) + 1, expr: node, argCount: jsCallArgCount(node)})
			} else if fn.Type() == "member_expression" {
				obj := fn.ChildByFieldName("object")
				prop := fn.ChildByFieldName("property")
				if prop != nil {
					receiver := ""
					if obj != nil {
						receiver = obj.Content(src)
					}
					*calls = append(*calls, jsDeferredCall{name: prop.Content(src), receiver: receiver, line: int(node.StartPoint().Row) + 1, isMember: true, expr: node, argCount: jsCallArgCount(node)})
				}
			}
		}
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		collectCallsInSubtree(node.NamedChild(index), src, calls)
	}
}
