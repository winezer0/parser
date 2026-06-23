package java

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaExtractor 创建新的 Java 提取器
func NewJavaExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJavaHandler())
}
