package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
)

type goLiteralCallContext struct {
	bodies *functions.FunctionBodyIndex
	src    []byte
	em     *tsemitter.NodeEmitter
}

// emitGoLiteralCall emits only actual literal invocations, with the call shell owned by its outer body.
func (h *GoHandler) emitGoLiteralCall(call goDeferredCall, ownerID string, context goLiteralCallContext) bool {
	literal := goCallableBase(call.callNode.ChildByFieldName(operationSyntaxFunctionField))
	if literal == nil || literal.Type() != operationSyntaxFunctionLiteral {
		return false
	}
	for _, id := range context.bodies.Order {
		entry := context.bodies.ByID[id]
		if entry.Declaration == nil || !entry.Declaration.Equal(literal) {
			continue
		}
		to := basetypes.ToNodeFromID(id)
		to.ArgCount = arity.CountFieldArguments(call.callNode, operationSyntaxArgumentsField)
		spec := tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeCalls, SourceNode: call.callNode, Origin: basetypes.OriginASTResolved}
		h.stampGoReturnUsage(&spec, call, ownerID, context.src, nil)
		context.em.Result.AddEdge(context.em.Edge(spec))
		if call.spawn && ownerID != context.em.FileID {
			context.em.Result.AddEdge(context.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: basetypes.ToNodeFromID(id), Kind: basetypes.EdgeSpawns, SourceNode: call.callNode, Origin: basetypes.OriginASTResolved, Meta: map[string]any{basetypes.MetaMode: basetypes.MetaModeGoroutine}}))
		}
		return true
	}
	return false
}
