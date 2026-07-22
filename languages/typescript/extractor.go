package typescript

import (
	"github.com/winezer0/parser/pipeline"
)

// NewTypeScriptExtractor creates a new TypeScript extractor
func NewTypeScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewTSHandler())
}
