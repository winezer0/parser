package python

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessRoutes 发射 Python 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *PyHandler) ProcessRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.minePyFlaskRoutes(root, src, em)
	h.minePyFastAPIRoutes(root, src, em)
	h.minePyDjangoRoutes(root, src, em)
}
