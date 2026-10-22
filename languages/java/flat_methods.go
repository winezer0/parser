package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitFlatMethod emits enum/top-level methods (no class prefix)
func (h *JavaHandler) emitFlatMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool, name string, startLine1 int) {
	def := m.Captures["method.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	nodeAuto14 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: arity.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto14)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto14.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	id := nodeAuto14.ID
	// Emit annotation edges, function shape
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaFunctionShape(id, def.Node, src, em, startLine1)
}
