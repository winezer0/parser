package java

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkJavaNodes 遍历 AST 节点，fn 返回 false 时不进入子节点
func walkJavaNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJavaNodes(node.NamedChild(i), fn)
	}
}

// emitJavaClosureNodes 遍历函数体中的 lambda_expression 闭包，发射 KindClosure + EdgeMemberOf
func emitJavaClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if body == nil {
		return
	}
	idx := 0
	walkJavaNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		offset := startLine
		if ownerStartLine > 0 {
			offset = startLine - ownerStartLine + 1
		}
		closureID := string(ownerID) + "#closure@+" + strconv.Itoa(offset)
		if idx > 0 {
			closureID += "#" + strconv.Itoa(idx)
		}
		idx++
		result.Nodes = append(result.Nodes, &basetypes.Node{
			ID:        basetypes.NodeString(closureID),
			Kind:      basetypes.KindClosure,
			Name:      "closure@" + strconv.Itoa(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguageJava,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		})
		result.Edges = append(result.Edges, &basetypes.Edge{
			From:       basetypes.NodeString(closureID),
			To:         basetypes.NodeString(ownerID),
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		})
		return false
	})
}

// javaFuncBody 从 AST 根节点查找函数/方法体节点
func javaFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			if body := node.ChildByFieldName("body"); body != nil {
				return body
			}
			return nil
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}
