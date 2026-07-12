package rust

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes 发射 Rust 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *RustHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAxumEdges(src, em)
	h.emitActixEdges(src, em)
}
