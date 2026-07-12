package javascript

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes 发射 JavaScript 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *JSHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineJSExpressRoutes(src, em)
	h.mineJSHonoRoutes(src, em)
	h.mineJSNextJSRoutes(src, em)
}
