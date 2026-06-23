package typescript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewTypeScriptExtractor 创建新的 TypeScript 提取器
func NewTypeScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewTSHandler())
}
