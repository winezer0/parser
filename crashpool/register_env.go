package crashpool

import (
	"encoding/json"
	"os"

	"github.com/winezer0/parser/config"
	langspec2 "github.com/winezer0/parser/languages/langspec"
	"github.com/winezer0/parser/tsmgr"
)

// registerWorkerGrammars 加载自定义 Tree-sitter 语法规则
// 从环境变量 GORTEX_CUSTOM_GRAMMARS 读取配置（JSON 数组，对应 config.GrammarSpec）
// 作用：保证隔离子进程和主进程使用完全一致的自定义语法规则
// 容错处理：环境变量为空、JSON 格式错误均直接静默跳过，不影响进程启动
func registerWorkerGrammars(reg *tsmgr.Registry) {
	raw := os.Getenv("GORTEX_CUSTOM_GRAMMARS")
	if raw == "" {
		return
	}
	var specs []config.GrammarSpec
	if err := json.Unmarshal([]byte(raw), &specs); err != nil {
		return
	}
	langspec2.RegisterCustomGrammars(reg, specs, nil)
}

// registerWorkerExtractorPlugins 加载自定义解析器插件
// 从环境变量 GORTEX_EXTRACTOR_PLUGINS 读取配置（JSON 数组，对应 config.ExtractorPluginSpec）
// 作用：让隔离子进程和主进程拥有相同的插件解析能力
// 容错处理：配置缺失、格式错误直接忽略
func registerWorkerExtractorPlugins(reg *tsmgr.Registry) {
	raw := os.Getenv("GORTEX_EXTRACTOR_PLUGINS")
	if raw == "" {
		return
	}
	var specs []config.ExtractorPluginSpec
	if err := json.Unmarshal([]byte(raw), &specs); err != nil {
		return
	}
	langspec2.RegisterExtractorPlugins(reg, specs, nil)
}

// registerWorkerFallbackChunkers 加载正则降级分块器
// 从环境变量 GORTEX_FALLBACK_CHUNKERS 读取配置（JSON 数组，对应 config.FallbackChunkerSpec）
// 作用：针对没有专属语法的文件，使用正则方案做降级解析，保证子进程行为与主进程一致
// 容错处理：配置异常直接静默跳过
func registerWorkerFallbackChunkers(reg *tsmgr.Registry) {
	raw := os.Getenv("GORTEX_FALLBACK_CHUNKERS")
	if raw == "" {
		return
	}
	var specs []config.FallbackChunkerSpec
	if err := json.Unmarshal([]byte(raw), &specs); err != nil {
		return
	}
	langspec2.RegisterFallbackChunkers(reg, specs, nil)
}
