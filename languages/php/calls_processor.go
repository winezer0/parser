package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits call edges collected for deferred processing.
// It implements the CallProcessor interface and is scheduled by the Pipeline after ExtractNodes completes.
func (h *PhpHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey)
	if !ok {
		return
	}
	h.emitPhpCallEdges(em, hc.calls, phpBuildTypeEnv(em.Root, src), src)
}
