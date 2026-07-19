package rust

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustClosureNodes 鍦?body 鑺傜偣鍐呮煡鎵?closure_expression锛屽彂灏勯棴鍖呰妭鐐瑰拰鎴愬憳杈?
func (h *RustHandler) emitRustClosureNodes(ownerID string, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkRustNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "closure_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:     basetypes.KindClosure,
			Name:     basetypes.MakeClosureName(startLine),
			FilePath: filePath, StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageRust, Meta: map[string]any{basetypes.MetaIsClosure: true},
			StartCol: 0, EndCol: 0,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: node.ID, To: ownerID,
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine,
			Origin: basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		return false
	})
}

// rustFuncBody 鍦ㄦ牴 AST 涓煡鎵句笌 node 瀵瑰簲鐨勫嚱鏁?鏂规硶瀹氫箟鐨?block 浣?
func rustFuncBody(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	targetLine := node.StartLine
	var found *sitter.Node
	walkRustNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "function_item" {
			return true
		}
		if int(n.StartPoint().Row)+1 != targetLine {
			return true
		}
		found = n.ChildByFieldName("body")
		return false
	})
	return found
}
