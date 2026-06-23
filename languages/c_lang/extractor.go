package c_lang

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCExtractor 创建新的 C 提取器
func NewCExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCHandler())
}
