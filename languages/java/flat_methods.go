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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindMethod, name, startLine1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil))
	// 发射注解边、函数形状
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaFunctionShape(id, def.Node, src, em.FilePath, startLine1, em.Result)
}
