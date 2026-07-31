package python

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes emits Python framework route edges.
// It implements the RouteProcessor interface and is scheduled by the pipeline after ProcessValueFlow completes.
func (h *PyHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.minePyFlaskRoutes(src, em)
	h.minePyFastAPIRoutes(src, em)
	h.minePyDjangoRoutes(src, em)
}
