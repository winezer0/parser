package cpp

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCppExtractor 创建新的 C++ 提取器
func NewCppExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCppHandler())
}
