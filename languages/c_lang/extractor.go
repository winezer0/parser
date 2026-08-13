package c_lang

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCExtractor creates a new C extractor
func NewCExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCHandler())
}

// NewCExtractorWithOptions creates a C extractor with stage options.
func NewCExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCHandler(), options)
}
