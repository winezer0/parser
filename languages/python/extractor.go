package python

import (
	"github.com/winezer0/parser/pipeline"
)

// NewPythonExtractor 创建新的 Python 提取器
func NewPythonExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPyHandler())
}
