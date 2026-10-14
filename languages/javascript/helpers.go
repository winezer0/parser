package javascript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsDeferredCall struct {
	name      string
	key       string
	receiver  string
	line      int
	isMember  bool
	isDynamic bool
	isNew     bool
	expr      *sitter.Node
	argCount  *basetypes.ArityRange
}

type jsDeferredVar struct {
	name    string
	defNode *sitter.Node
	line    int
	endLine int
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
			} else if fn.Type() == "subscript_expression" {
				obj := fn.ChildByFieldName("object")
				index := fn.ChildByFieldName("index")
				receiver := ""
				if obj != nil {
					receiver = obj.Content(src)
				}
				if index != nil {
					*calls = append(*calls, jsDeferredCall{
						key: index.Content(src), receiver: receiver,
						line: int(node.StartPoint().Row) + 1, isDynamic: true,
						expr: node, argCount: jsCallArgCount(node),
					})
				}
			}
		}
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		collectCallsInSubtree(node.NamedChild(index), src, calls)
	}
}
