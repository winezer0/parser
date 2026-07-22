package c_lang

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCExtractor creates a new C extractor
func NewCExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCHandler())
}
