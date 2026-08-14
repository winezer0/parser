package javascript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaScriptExtractor creates a new JavaScript extractor
func NewJavaScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJSHandler())
}

// NewJavaScriptExtractorWithOptions creates a JavaScript extractor with stage options.
func NewJavaScriptExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewJSHandler(), options)
}
