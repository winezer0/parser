package javascript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaScriptExtractor 创建新的 JavaScript 提取器
func NewJavaScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJSHandler())
}
