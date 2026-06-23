package golang

import (
	"github.com/winezer0/parser/pipeline"
)

// NewGoExtractor 创建新的 Go 提取器
func NewGoExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewGoHandler())
}
