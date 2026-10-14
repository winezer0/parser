package rust

import (
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsitter"
)

// rustDeferredCall Function call deferred for processing
type rustDeferredCall struct {
	name              string
	receiver          string
	line              int
	isSelector        bool
	isConsole         bool
	path              string
	node              *tsitter.Node
	isDynamic         bool
	dynamicKey        string
	dynamicExpression string
}

// rustDeferredRead Field read deferred for processing
type rustDeferredRead struct {
	receiver string
	field    string
	line     int
	col      int
}

// rustDeferredWrite Field write deferred for processing
type rustDeferredWrite struct {
	receiver string
	field    string
	line     int
	col      int
}

// typeEnv Type environment
type typeEnv = map[string]string

// NewRustExtractor Creates a new Rust extractor
func NewRustExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewRustHandler())
}

// NewRustExtractorWithOptions creates a Rust extractor with stage options.
func NewRustExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewRustHandler(), options)
}
