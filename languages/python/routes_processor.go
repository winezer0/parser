package python

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes 发射 Python 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *PyHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.minePyFlaskRoutes(src, em)
	h.minePyFastAPIRoutes(src, em)
	h.minePyDjangoRoutes(src, em)
}
