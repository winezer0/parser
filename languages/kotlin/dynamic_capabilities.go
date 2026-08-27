package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the Kotlin handler can emit.
func (h *KtHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
}

// ProcessCalls emits lazily collected call edges.
func (h *KtHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey)
	if !ok {
		return
	}
	h.emitDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
}

func (h *KtHandler) emitKotlinTypedAsEdge(fromID string, rawType, filePath string, line int, result *basetypes.ExtractionResult) {
	typeName := normalizeKotlinTypeName(rawType)
	if typeName == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageKotlin, IsResolved: false}
	edge := basetypes.MakeEdge(fromID, toNode, basetypes.EdgeTypedAs, filePath, line)
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(edge)
}
