package csharp

import (
	"github.com/winezer0/parser/pipeline"
)

// NewCSharpExtractor creates a new C# extractor
func NewCSharpExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCSharpHandler())
}
