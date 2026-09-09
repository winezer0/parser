package php

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Capabilities declares semantic evidence that the PHP handler can emit.
func (h *PhpHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
	}
}

// ProcessRoutes emits PHP framework route edges.
func (h *PhpHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitLaravelRoutes(src, em, index)
	h.emitThinkPHPRoutes(src, em, index)
	h.emitSymfonyRoutesWithIndex(src, em.FilePath, em, index)
}

// ProcessSQL emits local PDO/Laravel SQL call-site edges.
func (h *PhpHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	langframeworks.EmitSQLCallsiteEdges(src, func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}

// ProcessCalls emits call edges collected for deferred processing.
func (h *PhpHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey)
	if !ok {
		return
	}
	h.emitPhpCallEdges(em, hc.calls, phpBuildTypeEnv(em.Root, src), src)
}

// findChildByType finds the child node with the specified type.
func (h *PhpHandler) findChildByType(node *sitter.Node, typeName string) *sitter.Node {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == typeName {
			return child
		}
	}
	return nil
}
