package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction 发射函数节点
func (h *TSHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto19 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: langutils.CountFieldNamedChildren(def.Node, "parameters")})
	em.Result.AddNode(nodeAuto19)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto19.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto19.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}

// emitArrow 发射箭头函数节点
func (h *TSHandler) emitArrow(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["arrow.name"].Text
	def := m.Captures["arrow.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	nodeAuto31 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaFunctionShape: "arrow"}, ArgCount: langutils.CountFieldNamedChildren(def.Node, "parameters")})
	em.Result.AddNode(nodeAuto31)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto31.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto31.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
	return name
}

// emitArrowField 发射对象字面量内箭头函数字段节点
func (h *TSHandler) emitArrowField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	container := findEnclosingTSContainer(def.Node, src)
	nodeAuto42 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: container, Meta: map[string]any{basetypes.MetaReceiver: container, basetypes.MetaFunctionShape: "arrow_field"}, ArgCount: langutils.CountFieldNamedChildren(def.Node, "parameters")})
	em.Result.AddNode(nodeAuto42)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto42.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto42.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}

// emitClass 发射类节点
func (h *TSHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	meta := map[string]any{}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	}
	nodeAuto55 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto55)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto55.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto55.ID
	h.emitTSClassHeritage(def.Node, src, em.FilePath, id, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
	return id
}

// emitInterface 发射接口节点
func (h *TSHandler) emitInterface(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	meta := map[string]any{}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	}
	nodeAuto69 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindInterface, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto69)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto69.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto69.ID
	h.emitTSInterfaceHeritage(def.Node, src, em.FilePath, id, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}

// emitTypeAlias 发射类型别名节点
func (h *TSHandler) emitTypeAlias(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["type.name"].Text
	def := m.Captures["type.def"]
	meta := map[string]any{basetypes.MetaAlias: true}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	}
	nodeAuto82 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto82)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto82.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto82.ID
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}

// emitEnum 发射枚举节点
func (h *TSHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	meta := map[string]any{basetypes.MetaEnum: true}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	}
	nodeAuto94 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto94)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto94.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

// isExported 检查节点是否在 export_statement 内部
func isExported(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	cur := node.Parent()
	for cur != nil {
		if cur.Type() == "export_statement" {
			return true
		}
		// 到达模块/源文件层级仍未找到 export → 未导出
		if cur.Type() == "program" || cur.Type() == "module" {
			return false
		}
		cur = cur.Parent()
	}
	return false
}

// emitMethod 发射方法节点
func (h *TSHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	className := findEnclosingTSContainer(def.Node, src)
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	meta := tsMethodMeta(def.Node, src, className)
	id := em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: langutils.CountFieldNamedChildren(def.Node, "parameters")}))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
	// 查找已发射的类型节点 ID，避免重新构造 ID 导致与实际节点不匹配
	typeID := findTypeNodeID(em, className)
	if typeID == "" {
		return id
	}
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.Result.AddEdge(em.PrepareEdge(edge))
	return id
}

// emitClassProperty 发射类属性节点
func (h *TSHandler) emitClassProperty(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["prop.name"].Text
	def := m.Captures["prop.def"]
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{basetypes.MetaReceiver: className}
	if typeText := extractTSPropertyType(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	if tsIsStaticMember(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if v := tsExtractVisibility(def.Node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	id := em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	// 联合查找类型节点（优先已发射节点，回退未解析目标）
	if owner := findTSTypeOwnerID(em, em.Root, className, src); owner.ID != "" {
		if owner.IsResolved {
			em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: id, To: basetypes.ToNode{ID: owner.ID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
		} else {
			edge := basetypes.MakeEdge(id, owner, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

func tsMethodMeta(node *sitter.Node, src []byte, className string) map[string]any {
	meta := map[string]any{basetypes.MetaReceiver: className}
	if tsIsStaticMember(node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if v := tsExtractVisibility(node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	return meta
}

func extractTSPropertyType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return strings.TrimSpace(typeNode.Content(src))
}

func firstTSHeritageName(node *sitter.Node, src []byte, clauseType string) string {
	names := tsHeritageNames(node, src, clauseType)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func tsHeritageNames(node *sitter.Node, src []byte, clauseType string) []string {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != clauseType {
			continue
		}
		var names []string
		for j := 0; j < int(child.NamedChildCount()); j++ {
			part := child.NamedChild(j)
			if part == nil {
				continue
			}
			text := strings.TrimSpace(part.Content(src))
			if text == "" || text == "extends" || text == "implements" || text == "," {
				continue
			}
			names = append(names, normalizeTypeName(text))
		}
		return names
	}
	return nil
}

// findTypeNodeID 在已发射的节点列表中查找指定名称的类型/接口节点 ID。
func findTypeNodeID(em *basetypes.NodeEmitter, typeName string) string {
	for _, n := range em.Result.Nodes {
		if n.Name == typeName && (n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface) {
			return n.ID
		}
	}
	return ""
}

// findTSTypeOwnerID 联合查找类型节点：优先从已发射节点查找（支持嵌套类），
// 失败则创建未解析目标（支持类型后定义）。
// 返回 ToNode，调用方根据 IsResolved 选择正确的发射方式。
func findTSTypeOwnerID(em *basetypes.NodeEmitter, root *sitter.Node, className string, src []byte) basetypes.ToNode {
	// 1. 优先从已发射节点查找（处理嵌套类、泛型等复杂场景）
	if typeID := findTypeNodeID(em, className); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	// 2. 前向引用回退：创建未解析目标，由后续 resolver 延迟解析
	//    不构造 ID，避免指向不存在的节点产生错误边
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: className, IsResolved: false}
}
