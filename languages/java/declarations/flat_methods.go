package declarations

import (
	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitFlatMethod emits enum/top-level methods (no class prefix)
func (ctx *Context) emitFlatMethod(m prequery.QueryResult, name string, startLine1 int) {
	em := ctx.Emitter
	src := ctx.Source
	def := m.Captures["method.def"]
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	nodeAuto14 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaReceiverBinding: basetypes.CallReceiverNone}, ArgCount: arity.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto14)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto14.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	id := nodeAuto14.ID
	// Emit annotation edges, function shape
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaFunctionShape(id, def.Node, startLine1)
}
