package pipeline

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
)

const invalidAsyncBindingLimit = "pipeline: async binding limit must not be negative"

// ExtractOptions controls optional parser stages; zero value disables FullValueFlow.
type ExtractOptions struct {
	// MaxAsyncBindings bounds pending message reads; zero uses the shared default.
	MaxAsyncBindings int
	// ValueFlowLimits bounds local memory abstraction; zero fields use frozen defaults.
	ValueFlowLimits valueflow.Limits
	DisabledStages  map[StageID]bool
	EnabledStages   map[StageID]bool
	// MaxFullValueFlowEdges limits only value_flow edges appended by FullValueFlow; zero means unlimited.
	MaxFullValueFlowEdges int
	// MaxFullValueFlowCandidates limits selected callable IDs per extraction; zero means unlimited.
	MaxFullValueFlowCandidates int
	// MaxFullValueFlowComplexity limits cyclomatic complexity of selected callables; zero means unlimited.
	MaxFullValueFlowComplexity int
	// MaxFullValueFlowLoopDepth limits loop nesting of selected callables; zero means unlimited.
	MaxFullValueFlowLoopDepth int
	FullValueFlowCandidates   []string
}

// StageEnabled reports whether a parser stage is enabled.
func (o ExtractOptions) StageEnabled(stage StageID) bool {
	if o.EnabledStages[stage] {
		return true
	}
	if o.DisabledStages[stage] {
		return false
	}
	if stage == StageFullValueFlow {
		return false
	}
	return true
}

// DefaultExtractOptions returns the bounded parser configuration with FullValueFlow disabled.
func DefaultExtractOptions() ExtractOptions {
	return ExtractOptions{}
}

// FullValueFlowOptions returns an explicit configuration that enables FullValueFlow.
func FullValueFlowOptions() ExtractOptions {
	return ExtractOptions{EnabledStages: map[StageID]bool{StageFullValueFlow: true}}
}

// FullValueFlowForCandidates enables FullValueFlow for selected function IDs.
// An empty candidate list keeps the explicit full-flow stage file-wide.
func FullValueFlowForCandidates(candidates ...string) ExtractOptions {
	return ExtractOptions{
		EnabledStages:           map[StageID]bool{StageFullValueFlow: true},
		FullValueFlowCandidates: normalizeCandidates(candidates),
	}
}

// normalizeCandidates removes empty and duplicate function IDs while preserving order.
func normalizeCandidates(candidates []string) []string {
	seen := make(map[string]struct{}, len(candidates))
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if _, exists := seen[candidate]; exists {
			continue
		}
		seen[candidate] = struct{}{}
		result = append(result, candidate)
	}
	return result
}

func cloneExtractOptions(options ExtractOptions) ExtractOptions {
	cloned := make(map[StageID]bool, len(options.DisabledStages))
	for stage, disabled := range options.DisabledStages {
		cloned[stage] = disabled
	}
	enabled := make(map[StageID]bool, len(options.EnabledStages))
	for stage, value := range options.EnabledStages {
		enabled[stage] = value
	}
	return ExtractOptions{
		DisabledStages:             cloned,
		ValueFlowLimits:            options.ValueFlowLimits,
		MaxAsyncBindings:           options.MaxAsyncBindings,
		EnabledStages:              enabled,
		MaxFullValueFlowEdges:      options.MaxFullValueFlowEdges,
		MaxFullValueFlowCandidates: options.MaxFullValueFlowCandidates,
		MaxFullValueFlowComplexity: options.MaxFullValueFlowComplexity,
		MaxFullValueFlowLoopDepth:  options.MaxFullValueFlowLoopDepth,
		FullValueFlowCandidates:    normalizeCandidates(options.FullValueFlowCandidates),
	}
}

// ApplyExtractOptions creates a configured copy for extractors backed by the unified pipeline.
// Unsupported extractors are returned unchanged.
func ApplyExtractOptions(extractor basetypes.Extractor, options ExtractOptions) basetypes.Extractor {
	pipeline, ok := extractor.(*ExtractPipeline)
	if !ok {
		return extractor
	}
	return NewExtractPipelineWithOptions(pipeline.handler, options)
}
