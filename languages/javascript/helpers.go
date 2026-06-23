package javascript

import (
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
