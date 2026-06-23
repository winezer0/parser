package csharp

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCSharpExtractor 创建新的 C# 提取器
func NewCSharpExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCSharpHandler())
}
