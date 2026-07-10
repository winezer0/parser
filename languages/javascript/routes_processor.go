package javascript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessRoutes 发射 JavaScript 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *JSHandler) ProcessRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineJSExpressRoutes(root, src, em)
	h.mineJSHonoRoutes(root, src, em)
	h.mineJSNextJSRoutes(root, src, em)
}
