package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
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

func (h *KtHandler) emitKotlinTypedAsEdge(fromID string, rawType string, line int, em *tsemitter.NodeEmitter) {
	ref := kotlinDeclaredTypeRef(rawType)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: fromID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred})
	emitKotlinRawCompositeTypeReferences(fromID, ref, em, line)
}
