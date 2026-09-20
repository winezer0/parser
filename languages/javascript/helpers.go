package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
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

// findJSClassNodeInAST Finds a class_declaration node with the specified name from the AST root node.
// Returns the node pointer, starting row (0 base), starting column (0 base), and node type (KindType).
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
			return child, int(child.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column), basetypes.KindType
		}
	}
	return nil, 0, 0, ""
}

// findJSClassOwnerID joint search type node: first search from the launched node, if failed, create an unresolved target.
// Returning ToNode, the caller selects the correct emission method based on IsResolved.
func findJSClassOwnerID(em *tsemitter.NodeEmitter, root *sitter.Node, className string, src []byte) basetypes.ToNode {
	// 1. Prioritize search from launched nodes (handling complex scenarios such as nested classes)
	if typeID := em.FindNodeID(basetypes.KindType, className); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	// 2. Fallback: Create an unresolved target and delay resolution by subsequent resolver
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
	if m.Captures["callx.expr"] != nil {
		expr := m.Captures["callx.expr"]
		return append(calls, jsDeferredCall{
			key:       m.Captures["callx.key"].Text,
			receiver:  m.Captures["callx.receiver"].Text,
			line:      expr.StartLine + 1,
			isDynamic: true,
			expr:      expr.Node,
			argCount:  jsCallArgCount(expr.Node),
		})
	}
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
			expr:     expr.Node,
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
