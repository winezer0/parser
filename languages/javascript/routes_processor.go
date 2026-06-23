package javascript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessRoutes 发射 JavaScript 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *JSHandler) ProcessRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	mineJSExpressRoutes(root, src, em)
	mineJSHonoRoutes(root, src, em)
	mineJSNextJSRoutes(root, src, em)
}
