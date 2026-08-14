package csharp

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCSharpExtractor creates a new C# extractor
func NewCSharpExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCSharpHandler())
}

// NewCSharpExtractorWithOptions creates a C# extractor with stage options.
func NewCSharpExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCSharpHandler(), options)
}
