package cpp

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppFuncBody 从 AST 根节点查找函数/方法体
func cppFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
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

// emitCppClosureNodes 遍历函数体中的 lambda_expression，为每个闭包发射：
//   - KindClosure 节点
//   - EdgeMemberOf 指向外部函数
func emitCppClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if body == nil {
		return
	}
	idx := 0
	walkCppNodes(body, func(n *sitter.Node) bool {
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
			Language:  basetypes.LanguageCpp,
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

// walkCppNodes 遍历 AST 节点，每个节点调用 visit 回调
// visit 返回 false 时停止递归该节点的子节点
func walkCppNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkCppNodes(node.NamedChild(i), visit)
	}
}
