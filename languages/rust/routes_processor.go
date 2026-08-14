package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessRoutes Emits Rust framework route edges
func (h *RustHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAxumEdges(src, em, ctx)
	h.emitActixEdges(src, em, ctx)
}
