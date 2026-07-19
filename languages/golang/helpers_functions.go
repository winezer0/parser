package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// isGoroutineSpawn 检查调用表达式是否为 goroutine 启动
func isGoroutineSpawn(callNode *sitter.Node) bool {
	if callNode == nil {
		return false
	}
	parent := callNode.Parent()
	if parent == nil {
		return false
	}
	// go_statement 包含调用表达式
	return parent.Type() == "go_statement"
}

// buildFuncSignature 构建函数签名字符串
func buildFuncSignature(name string, params, result *prequery.CapturedNode) string {
	sig := "func " + name
	if params != nil {
		sig += "(" + stripNewlines(params.Text) + ")"
	}
	if result != nil {
		sig += " " + stripNewlines(result.Text)
	}
	return sig
}

// stripNewlines 去除字符串中的换行符并压缩空白
func stripNewlines(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

// importPathValues 从别名→路径映射中提取所有路径值
func importPathValues(imports map[string]string) []string {
	var paths []string
	for _, p := range imports {
		paths = append(paths, p)
	}
	return paths
}

// disambiguateIDSimple 简单的 ID 去重版本
func disambiguateIDSimple(seen map[string]bool, baseID string, _ int) (string, bool) {
	if !seen[baseID] {
		seen[baseID] = true
		return baseID, true
	}
	return "", false
}

// goParamNodeID 返回 Go 参数节点的规范 ID
func goParamNodeID(name string, _ int, filePath string, line int) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: filePath, StartLine: line, IsResolved: false},
		nil,
	)
}

// goFuncBodyForNode 从 AST 根节点中查找函数体
func goFuncBodyForNode(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	// 根据节点的起始行在 AST 中找到对应的函数/方法声明
	var result *sitter.Node
	var walkFn func(n *sitter.Node)
	walkFn = func(n *sitter.Node) {
		if n == nil || result != nil {
			return
		}
		switch n.Type() {
		case "function_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		case "method_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walkFn(n.NamedChild(i))
		}
	}
	walkFn(root)
	return result
}

// findGoTypeNodeInAST 从 AST 根节点查找指定名称的类型定义节点。
// 在 Go 中，类型定义都在 source_file 顶层的 type_declaration 内。
// 返回节点指针、起始行（0基）、起始列（0基）、节点种类（KindType/KindInterface）。
// findGoTypeNodeInAST 从 AST 根节点查找指定名称的类型定义节点。
// 在 Go 中，类型定义都在 source_file 顶层的 type_declaration 内。
// 返回节点指针、起始行（0基）、起始列（0基）、节点种类（KindType/KindInterface）。
func findGoTypeNodeInAST(root *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || name == "" {
		return nil, 0, 0, ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || child.Type() != "type_declaration" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			spec := child.NamedChild(j)
			if spec == nil || spec.Type() != "type_spec" {
				continue
			}
			nameNode := spec.ChildByFieldName("name")
			if nameNode == nil {
				continue
			}
			if nameNode.Content(src) != name {
				continue
			}
			typeNode := spec.ChildByFieldName("type")
			kind := basetypes.KindType
			if typeNode != nil && typeNode.Type() == "interface_type" {
				kind = basetypes.KindInterface
			}
			return spec, int(spec.StartPoint().Row), int(spec.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}
