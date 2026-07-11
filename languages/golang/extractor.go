package golang

import (
	"github.com/winezer0/parser/pipeline"
)

// goEnvHelperNames 内置 env-or-default 助手函数名白名单
// 通过 SetEnvHelpers 直接注入 GoHandler，用于 Temporal 工作流分析中
// 识别 env-or-default 助手函数（如 GetEnvOrDefault("KEY", "default")）。
var goEnvHelperNames = []string{
	"GetEnvOrDefault",
	"GetEnvOrDefaultValue",
	"EnvOr",
	"GetenvDefault",
	"GetEnvDefault",
}

// NewGoExtractor 创建新的 Go 提取器
// 直接通过 SetEnvHelpers 注入配置，不走 pipeline 中转
func NewGoExtractor() *pipeline.ExtractPipeline {
	h := NewGoHandler()
	h.SetEnvHelpers(goEnvHelperNames)
	return pipeline.NewExtractPipeline(h)
}
