package rust

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes Emits Rust framework route edges
func (h *RustHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAxumEdges(src, em)
	h.emitActixEdges(src, em)
}
