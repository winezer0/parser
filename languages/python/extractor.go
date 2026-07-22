package python

import (
	"github.com/winezer0/parser/pipeline"
)

// NewPythonExtractor creates a new Python extractor
func NewPythonExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPyHandler())
}
