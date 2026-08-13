package typescript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewTypeScriptExtractor creates a new TypeScript extractor
func NewTypeScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewTSHandler())
}

// NewTypeScriptExtractorWithOptions creates a TypeScript extractor with stage options.
func NewTypeScriptExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewTSHandler(), options)
}
