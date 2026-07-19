package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

// emitFlatMethod 发射枚举/顶层方法（无类前缀）
func (h *JavaHandler) emitFlatMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, name string, startLine1 int) {
	def := m.Captures["method.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto14 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto14)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto14.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	id := nodeAuto14.ID
	// 发射注解边、函数形状
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaFunctionShape(id, def.Node, src, em.FilePath, startLine1, em.Result)
}
