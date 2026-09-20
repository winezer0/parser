package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkJSNodes traverses AST nodes, and does not enter child nodes when fn returns false
func walkJSNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJSNodes(node.NamedChild(i), fn)
	}
}

// emitJSClosureNodes traverses the arrow_function closure in the function body and emits KindClosure + EdgeMemberOf
func (h *JSHandler) emitJSClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, closureFunctionIDs map[string]string) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkJSNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindClosure, Name: closureName,
			StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndLine: int(n.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguageJavaScript, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		closureID := node.ID
		result.AddNode(node)
		if closureFunctionIDs != nil {
			bestCol := -1
			bestID := ""
			for _, candidate := range result.Nodes {
				if candidate == nil || (candidate.Kind != basetypes.KindFunction && candidate.Kind != basetypes.KindMethod) {
					continue
				}
				if candidate.FilePath == filePath && candidate.StartLine == startLine && candidate.EndLine == int(n.EndPoint().Row)+1 && candidate.StartCol <= basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column) && candidate.StartCol >= bestCol {
					bestCol = candidate.StartCol
					bestID = candidate.ID
				}
			}
			if bestID != "" {
				closureFunctionIDs[bestID] = closureID
			}
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		h.emitJSClosureCaptures(closureID, n, src, em)
		return false
	})
}

func (h *JSHandler) emitJSClosureCaptures(closureID string, arrowFn *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if arrowFn == nil {
		return
	}
	body := arrowFn.ChildByFieldName("body")
	if body == nil {
		return
	}
	locals := map[string]bool{}
	collect := func(root *sitter.Node) {
		walkJSNodes(root, func(node *sitter.Node) bool {
			if node == nil {
				return false
			}
			if node.Type() == "arrow_function" || node.Type() == "function_declaration" {
				return false
			}
			if node.Type() == "identifier" {
				locals[strings.TrimSpace(node.Content(src))] = true
			}
			return true
		})
	}
	collect(arrowFn.ChildByFieldName("parameters"))
	collect(arrowFn.ChildByFieldName("parameter"))
	walkJSNodes(body, func(node *sitter.Node) bool {
		if node.Type() == "arrow_function" || node.Type() == "function_declaration" {
			return false
		}
		if node.Type() == "variable_declarator" {
			collect(node.ChildByFieldName("name"))
		}
		return true
	})

	seen := map[string]bool{}
	walkJSNodes(body, func(node *sitter.Node) bool {
		if node.Type() == "arrow_function" || node.Type() == "function_declaration" {
			return false
		}
		if node.Type() != "identifier" {
			return true
		}
		name := strings.TrimSpace(node.Content(src))
		if name == "" || locals[name] || jsClosureIgnoredName(name) || seen[name] {
			return true
		}
		parent := node.Parent()
		if parent != nil && parent.Type() == "member_expression" && parent.ChildByFieldName("property") != nil && parent.ChildByFieldName("property").Equal(node) {
			return true
		}
		seen[name] = true
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguageJavaScript, IsResolved: false},
			Kind: basetypes.EdgeCaptures, Line: int(node.StartPoint().Row) + 1,
			Origin: basetypes.OriginASTInferred,
			Meta:   map[string]any{basetypes.MetaCapturedVar: name, basetypes.MetaName: name},
		}))
		return true
	})
}

func jsClosureIgnoredName(name string) bool {
	switch name {
	case "this", "undefined", "null", "true", "false", "console", "Math", "JSON", "Promise", "Array", "Object", "String", "Number", "Boolean", "Date", "RegExp", "Error", "Set", "Map", "Symbol", "BigInt", "require", "module", "exports":
		return true
	default:
		return false
	}
}
