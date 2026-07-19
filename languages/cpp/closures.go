package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppFuncBody 浠?AST 鏍硅妭鐐规煡鎵惧嚱鏁?鏂规硶浣?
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

// emitCppClosureNodes 閬嶅巻鍑芥暟浣撲腑鐨?lambda_expression锛屼负姣忎釜闂寘鍙戝皠锛?
//   - KindClosure 鑺傜偣
//   - EdgeMemberOf 鎸囧悜澶栭儴鍑芥暟
func (h *CppHandler) emitCppClosureNodes(ownerID string, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkCppNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      basetypes.MakeClosureName(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCpp,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
			StartCol:  0,
			EndCol:    0,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		return false
	})
}

// walkCppNodes 閬嶅巻 AST 鑺傜偣锛屾瘡涓妭鐐硅皟鐢?visit 鍥炶皟
// visit 杩斿洖 false 鏃跺仠姝㈤€掑綊璇ヨ妭鐐圭殑瀛愯妭鐐?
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
