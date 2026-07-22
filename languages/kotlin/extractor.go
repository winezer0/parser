package kotlin

import (
	"github.com/winezer0/parser/pipeline"
)

// kotlinDeferredCall deferred function call processing
type kotlinDeferredCall struct {
	name          string
	receiver      string
	line          int
	isMember      bool
	isConstructor bool
}

// kotlinDeferredRead deferred processing of field reading
type kotlinDeferredRead struct {
	name     string
	receiver string
	line     int
}

// kotlinDeferredWrite deferred processing of field writing
type kotlinDeferredWrite struct {
	name     string
	receiver string
	line     int
}

// typeEnv type environment
type typeEnv = map[string]string

// NewKotlinExtractor creates a new Kotlin extractor
func NewKotlinExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewKtHandler())
}
