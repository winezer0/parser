package golang

import (
	"github.com/winezer0/parser/pipeline"
)

// goEnvHelperNames 内置 env-or-default 助手函数名白名单
// 作为默认配置通过 SetConfig 传入 Initializable.Init，激活 Initializable 机制。
// 外部调用方可通过 SetConfig 扩展此名单。
//
// 使用场景：Go 的 Temporal 工作流分析中识别 env-or-default 助手函数
// （如 GetEnvOrDefault("KEY", "default") → 函数产物追踪）。
var goEnvHelperNames = []string{
	"GetEnvOrDefault",
	"GetEnvOrDefaultValue",
	"EnvOr",
	"GetenvDefault",
	"GetEnvDefault",
}

// NewGoExtractor 创建新的 Go 提取器
// 同时通过 SetConfig 传递内置 env_helpers 白名单，激活 Initializable.Init 机制
func NewGoExtractor() *pipeline.ExtractPipeline {
	lp := pipeline.NewExtractPipeline(NewGoHandler())
	lp.SetConfig(map[string]any{
		"env_helpers": goEnvHelperNames,
	})
	return lp
}
