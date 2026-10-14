package kotlin

import (
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsitter"
)

// kotlinDeferredCall deferred function call processing
type kotlinDeferredCall struct {
	name              string
	receiver          string
	receiverType      string
	line              int
	isMember          bool
	isConstructor     bool
	isDynamic         bool
	dynamicKey        string
	dynamicMechanism  string
	dynamicExpression string
	node              *tsitter.Node
}

// kotlinDeferredRead deferred processing of field reading
type kotlinDeferredRead struct {
	name         string
	receiver     string
	receiverType string
	line         int
	col          int
	node         *tsitter.Node
}

// kotlinDeferredWrite deferred processing of field writing
type kotlinDeferredWrite struct {
	name         string
	receiver     string
	receiverType string
	line         int
	col          int
	node         *tsitter.Node
}

// NewKotlinExtractor creates a new Kotlin extractor
func NewKotlinExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewKtHandler())
}

// NewKotlinExtractorWithOptions creates a Kotlin extractor with stage options.
func NewKotlinExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewKtHandler(), options)
}
