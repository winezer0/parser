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
	id := em.AddNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, langutils.CountFieldNamedChildren(def.Node, "parameters"))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

// emitArrow 发射箭头函数节点
func (h *TSHandler) emitArrow(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["arrow.name"].Text
	def := m.Captures["arrow.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	id := em.AddNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", map[string]any{basetypes.MetaFunctionShape: "arrow"}, langutils.CountFieldNamedChildren(def.Node, "parameters"))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	return name
}

// emitArrowField 发射对象字面量内箭头函数字段节点
func (h *TSHandler) emitArrowField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	container := findEnclosingTSContainer(def.Node, src)
	id := em.AddNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, container, map[string]any{basetypes.MetaReceiver: container, basetypes.MetaFunctionShape: "arrow_field"}, langutils.CountFieldNamedChildren(def.Node, "parameters"))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

// emitClass 发射类节点
func (h *TSHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	id := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil)
	h.emitTSClassHeritage(def.Node, src, em.FilePath, id, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	return id
}

// emitInterface 发射接口节点
func (h *TSHandler) emitInterface(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	id := em.AddNodeAndDefines(basetypes.KindInterface, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil)
	h.emitTSInterfaceHeritage(def.Node, src, em.FilePath, id, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

// emitTypeAlias 发射类型别名节点
func (h *TSHandler) emitTypeAlias(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["type.name"].Text
	def := m.Captures["type.def"]
	id := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", map[string]any{basetypes.MetaAlias: true}, nil)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

// emitEnum 发射枚举节点
func (h *TSHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", map[string]any{basetypes.MetaEnum: true}, nil)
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
	id := em.AddNode(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, meta, langutils.CountFieldNamedChildren(def.Node, "parameters"))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitTSGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	typeID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, className, em.PkgName, "", nil)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.Result.AddEdge(edge)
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
	id := em.AddNode(basetypes.KindField, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, meta, nil)
	typeID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, className, em.PkgName, "", nil)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.Result.AddEdge(edge)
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
