package tsemitter

import "github.com/winezer0/parser/basetypes"

// invocationAwaitKey preserves exact source and target-independent occurrence identity.
type invocationAwaitKey struct {
	caller, file, site, occurrence string
	line, column                   int
}

// NormalizeInvocationAwaitFacts shares proven await syntax with exact argument/result bindings.
// Bindings with conflicting or ambiguous call evidence remain unchanged.
func (e *NodeEmitter) NormalizeInvocationAwaitFacts() {
	if e == nil || e.Result == nil {
		return
	}
	calls := make(map[invocationAwaitKey][]*basetypes.Edge)
	for _, call := range e.Result.Edges {
		if call == nil || call.Kind != basetypes.EdgeCalls || call.Meta[basetypes.MetaCallResultAwaited] != true {
			continue
		}
		key := awaitBindingKey(call, call.From)
		if key.site != "" && key.occurrence != "" {
			calls[key] = append(calls[key], call)
		}
	}
	if len(calls) == 0 {
		return
	}
	for _, call := range e.Result.Edges {
		if call == nil || call.Kind != basetypes.EdgeCalls || call.Meta[basetypes.MetaCallResultAwaited] == true {
			continue
		}
		key := awaitBindingKey(call, call.From)
		if _, exists := calls[key]; exists {
			calls[key] = append(calls[key], call)
		}
	}
	for _, binding := range e.Result.Edges {
		if binding == nil || (binding.Kind != basetypes.EdgeArgOf && binding.Kind != basetypes.EdgeReturnsTo) {
			continue
		}
		caller, _ := binding.Meta[basetypes.MetaCallerCallable].(string)
		matched, awaited, conflict := false, false, false
		for _, call := range calls[awaitBindingKey(binding, caller)] {
			if !e.callMatchesBindingTarget(call, invocationBindingTargets(binding, caller)) {
				continue
			}
			value := call.Meta[basetypes.MetaCallResultAwaited] == true
			if matched && awaited != value {
				conflict = true
			}
			matched, awaited = true, value
		}
		if matched && awaited && !conflict {
			if binding.Meta == nil {
				binding.Meta = make(map[string]any)
			}
			binding.Meta[basetypes.MetaCallResultAwaited] = true
		}
	}
}

// awaitBindingKey reads an existing exact occurrence without inventing a fallback site.
func awaitBindingKey(edge *basetypes.Edge, caller string) invocationAwaitKey {
	site, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
	occurrence, _ := edge.Meta[basetypes.MetaOccurrenceID].(string)
	return invocationAwaitKey{caller: caller, file: edge.SourceFile, site: site, occurrence: occurrence, line: edge.Line, column: edge.SourceCol}
}
