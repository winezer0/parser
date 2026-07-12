package php

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessRoutes 发射 PHP 框架路由边
// 实现 RouteProcessor 接口，在 ProcessDataflow 完成后由 Pipeline 调度
func (h *PhpHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitLaravelRoutes(src, em.FilePath, em)
	h.emitThinkPHPRoutes(src, em.FilePath, em)
	h.emitSymfonyRoutes(src, em.FilePath, em)
}
