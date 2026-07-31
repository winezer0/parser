package php

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes emits PHP framework route edges.
// It implements the RouteProcessor interface and is scheduled by the Pipeline after ProcessValueFlow completes.
func (h *PhpHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitLaravelRoutes(src, em.FilePath, em)
	h.emitThinkPHPRoutes(src, em.FilePath, em)
	h.emitSymfonyRoutes(src, em.FilePath, em)
}
