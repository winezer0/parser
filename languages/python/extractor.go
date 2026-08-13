package python

import (
	"github.com/winezer0/parser/pipeline"
)

// NewPythonExtractor creates a new Python extractor
func NewPythonExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPyHandler())
}

// NewPythonExtractorWithOptions creates a Python extractor with stage options.
func NewPythonExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewPyHandler(), options)
}
