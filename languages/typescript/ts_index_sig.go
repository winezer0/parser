package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitClassIndexSignature 发射类索引签名字段节点
// 索引签名 [key: string]: any 允许动态属性访问，是潜在的类型安全逃逸点
// 审计价值：标记反序列化漏洞入口、原型污染风险
func (h *TSHandler) emitClassIndexSignature(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["idx.name"].Text
	def := m.Captures["idx.def"]
	if name == "" || def == nil {
		return
	}
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaIsIndexSig: true,
	}
	if typeText := extractTSTypeAnnotation(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)))
}

// extractTSTypeAnnotation 从节点的 type_annotation 子节点提取类型文本
func extractTSTypeAnnotation(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return typeNode.Content(src)
}
