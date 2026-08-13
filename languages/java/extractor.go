package java

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaExtractor creates a new Java extractor
func NewJavaExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJavaHandler())
}

// NewJavaExtractorWithOptions creates a Java extractor with stage options.
func NewJavaExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewJavaHandler(), options)
}
