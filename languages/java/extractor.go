package java

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaExtractor creates a new Java extractor
func NewJavaExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJavaHandler())
}
