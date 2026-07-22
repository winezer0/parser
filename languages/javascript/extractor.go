package javascript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewJavaScriptExtractor creates a new JavaScript extractor
func NewJavaScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJSHandler())
}
