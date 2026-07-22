package golang

import (
	"github.com/winezer0/parser/pipeline"
)

// goEnvHelperNames built-in env-or-default helper function name whitelist
// Directly inject GoHandler through SetEnvHelpers for use in Temporal workflow analysis
// Recognize env-or-default helper functions (such as GetEnvOrDefault("KEY", "default")).
var goEnvHelperNames = []string{
	"GetEnvOrDefault",
	"GetEnvOrDefaultValue",
	"EnvOr",
	"GetenvDefault",
	"GetEnvDefault",
}

// NewGoExtractor creates a new Go extractor
// Inject configuration directly through SetEnvHelpers without going through pipeline transfer
func NewGoExtractor() *pipeline.ExtractPipeline {
	h := NewGoHandler()
	h.SetEnvHelpers(goEnvHelperNames)
	return pipeline.NewExtractPipeline(h)
}
