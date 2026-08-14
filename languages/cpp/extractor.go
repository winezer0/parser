package cpp

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCppExtractor creates a new C++ extractor  C++
func NewCppExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCppHandler())
}

// NewCppExtractorWithOptions creates a C++ extractor with stage options.
func NewCppExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCppHandler(), options)
}
