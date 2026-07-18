package php

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *PhpHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey)
	if !ok {
		return
	}
	h.emitPhpCallEdges(em, hc.calls, phpBuildTypeEnv(em.Root, src), src)
}
