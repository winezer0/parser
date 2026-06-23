package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppTemplateParams 从 template_declaration 中提取模板参数并生成 KindGenericParam 节点
// 通过向上遍历父节点查找包含当前声明的 template_declaration
func emitCppTemplateParams(declNode *sitter.Node, ownerID string, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if declNode == nil {
		return
	}
	parent := declNode.Parent()
	if parent == nil {
		return
	}
	if parent.Type() != "template_declaration" {
		return
	}
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil || child.Type() != "template_parameter_list" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			param := child.NamedChild(j)
			if param == nil {
				continue
			}
			paramName := cppTemplateParamName(param, src)
			if paramName == "" {
				continue
			}
			gpID := ownerID + "#tparam:" + paramName
			line := int(param.StartPoint().Row) + 1
			result.Nodes = append(result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(gpID), Kind: basetypes.KindGenericParam, Name: paramName,
				FilePath: filePath, StartLine: line, EndLine: line,
				Language: basetypes.LanguageCpp,
			})
			result.Edges = append(result.Edges, basetypes.MakeEdge(
				basetypes.NodeString(gpID),
				basetypes.ToNode{ID: basetypes.NodeString(ownerID), IsResolved: true},
				basetypes.EdgeMemberOf, filePath, line,
			))
			// typed_as 边：C++ 模板参数无统一约束语法（typename/class/concept 等），
			// 统一兜底为 TypeNameAny，保证每个模板参数都有类型边
			toNode := basetypes.MakeToNodeTYPE("", basetypes.TypeNameAny, "")
			edge := basetypes.MakeEdge(basetypes.NodeString(gpID), toNode, basetypes.EdgeTypedAs, filePath, line)
			edge.Origin = basetypes.OriginASTInferred
			result.Edges = append(result.Edges, edge)
		}
	}
}

// cppTemplateParamName 提取单个模板参数的名称
// 支持 type_parameter_declaration（typename T）、parameter_declaration（int N）
// 注意：tree-sitter-cpp 的 type_parameter_declaration 没有 name 字段，type_identifier 是第一个命名子节点
func cppTemplateParamName(param *sitter.Node, src []byte) string {
	switch param.Type() {
	case "type_parameter_declaration":
		if nameNode := param.NamedChild(0); nameNode != nil && nameNode.Type() == "type_identifier" {
			return nameNode.Content(src)
		}
	case "parameter_declaration":
		if nameNode := param.ChildByFieldName("name"); nameNode != nil {
			return nameNode.Content(src)
		}
	}
	return ""
}
