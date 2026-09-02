package basetypes

import (
	"sort"
	"strings"
)

// FlowDir describes the semantic direction of an edge in a flow profile.
type FlowDir string

const (
	FlowForward FlowDir = "forward"
	FlowReverse FlowDir = "reverse"
	FlowNone    FlowDir = "none"
)

// FlowProfile selects the semantic graph exposed to a flow query.
type FlowProfile string

const (
	FlowCall     FlowProfile = "call"
	FlowData     FlowProfile = "data"
	FlowEvent    FlowProfile = "event"
	FlowContract FlowProfile = "contract"
	FlowRelation FlowProfile = "relation"

	FlowControlFlow = "controlflow"
	FlowDataFlow    = "dataflow"
)

// FlowDirOf returns the semantic direction of kind in profile.
func FlowDirOf(profile FlowProfile, kind EdgeKind) FlowDir {
	switch profile {
	case FlowCall:
		switch kind {
		case EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry, EdgeDispatchesTo, EdgeRouteDispatches:
			return FlowForward
		case EdgeImplements, EdgeExtends, EdgeProvides:
			return FlowReverse
		}
	case FlowData:
		switch kind {
		case EdgeValueFlow, EdgeArgOf, EdgeReturnsTo, EdgeCaptures, EdgeWrites, EdgeSends:
			return FlowForward
		case EdgeReads, EdgeRecvs:
			return FlowReverse
		}
	case FlowEvent:
		switch kind {
		case EdgeEmits, EdgeProvides:
			return FlowForward
		case EdgeListensOn, EdgeConsumes, EdgeMatches:
			return FlowReverse
		}
	case FlowContract:
		switch kind {
		case EdgeConsumes, EdgeMatches:
			return FlowForward
		case EdgeProvides:
			return FlowReverse
		}
	case FlowRelation:
		return FlowForward
	}
	return FlowNone
}

// FlowKinds returns the default edge kinds for profile.
func FlowKinds(profile FlowProfile) []EdgeKind {
	switch profile {
	case FlowCall:
		return []EdgeKind{EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry, EdgeDispatchesTo, EdgeRouteDispatches}
	case FlowData:
		return []EdgeKind{EdgeValueFlow, EdgeArgOf, EdgeReturnsTo, EdgeCaptures, EdgeWrites, EdgeReads, EdgeSends, EdgeRecvs}
	case FlowEvent:
		return []EdgeKind{EdgeEmits, EdgeListensOn, EdgeProvides, EdgeConsumes, EdgeMatches}
	case FlowContract:
		return []EdgeKind{EdgeProvides, EdgeConsumes, EdgeMatches}
	case FlowRelation:
		return append([]EdgeKind(nil), knownEdgeKinds...)
	default:
		return nil
	}
}

// VisualEdgeKinds lists the canonical edge kinds used by the graph visualization.
var VisualEdgeKinds = []EdgeKind{
	EdgeCalls, EdgeImports, EdgeReferences,
	EdgeExtends, EdgeImplements, EdgeTypedAs,
	EdgeReturns, EdgeInstantiates, EdgeReExports,
	EdgeValueFlow, EdgeArgOf, EdgeReturnsTo,
	EdgeReads, EdgeDependsOnModule,
}

// EdgeKindStrings converts edge kinds to their canonical string values.
func EdgeKindStrings(kinds []EdgeKind) []string {
	result := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		result = append(result, string(kind))
	}
	return result
}

// GetVisualEdgeKinds returns the canonical string kinds used by graph visualization.
func GetVisualEdgeKinds() []string {
	return EdgeKindStrings(VisualEdgeKinds)
}

// FlowKindSet returns the canonical string keys for a flow profile.
func FlowKindSet(profile FlowProfile) map[string]struct{} {
	result := make(map[string]struct{})
	for _, kind := range FlowKinds(profile) {
		result[string(kind)] = struct{}{}
	}
	return result
}

// FlowKindGroups groups available edge kinds under the control-flow and data-flow categories.
func FlowKindGroups(available map[string]bool) map[string][]string {
	callKinds := FlowKindSet(FlowCall)
	dataKinds := FlowKindSet(FlowData)
	groups := map[string][]string{FlowControlFlow: {}, FlowDataFlow: {}}
	for kind := range available {
		normalized := strings.ToLower(kind)
		if _, ok := callKinds[normalized]; ok {
			groups[FlowControlFlow] = append(groups[FlowControlFlow], kind)
			continue
		}
		if _, ok := dataKinds[normalized]; ok {
			groups[FlowDataFlow] = append(groups[FlowDataFlow], kind)
		}
	}
	for _, kinds := range groups {
		sort.Strings(kinds)
	}
	return groups
}
