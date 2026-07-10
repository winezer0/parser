package php

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessRoutes 发射 PHP 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *PhpHandler) ProcessRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitLaravelRoutes(root, src, em.FilePath, em.Result)
	h.emitThinkPHPRoutes(root, src, em.FilePath, em.Result)
	h.emitSymfonyRoutes(root, src, em.FilePath, em.Result)
}
