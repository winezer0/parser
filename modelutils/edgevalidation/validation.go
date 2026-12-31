// Package edgevalidation validates semantic invariants of parser graph edges.
package edgevalidation

import (
	"fmt"
	"sort"

	"github.com/winezer0/parser/basetypes"
)

// UncontractedKinds returns distinct edge kinds without a semantic contract.
func UncontractedKinds(edges []*basetypes.Edge) []basetypes.EdgeKind {
	seen := make(map[basetypes.EdgeKind]struct{})
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		if _, ok := basetypes.EdgeSemanticContractFor(edge.Kind); !ok {
			seen[edge.Kind] = struct{}{}
		}
	}
	result := make([]basetypes.EdgeKind, 0, len(seen))
	for kind := range seen {
		result = append(result, kind)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// Validate checks endpoint kinds using extraction facts or existing encoded endpoints.
func Validate(result *basetypes.ExtractionResult, edge *basetypes.Edge) error {
	if edge == nil {
		return fmt.Errorf("edge is nil")
	}
	_, ok := basetypes.EdgeSemanticContractFor(edge.Kind)
	if !ok {
		return nil
	}
	from := result.EdgeSourceIdentity(edge)
	to := result.EdgeTargetIdentity(edge)
	return ValidateEndpointKinds(edge, from.NodeKind, to.NodeKind)
}

// ValidateEndpointKinds checks the relation using the authoritative endpoint kinds.
func ValidateEndpointKinds(edge *basetypes.Edge, from, to basetypes.NodeKind) error {
	if edge == nil {
		return fmt.Errorf("edge is nil")
	}
	contract, ok := basetypes.EdgeSemanticContractFor(edge.Kind)
	if !ok {
		return nil
	}
	if !containsNodeKind(contract.From, from) {
		return fmt.Errorf("%s from kind %q is not allowed", edge.Kind, from)
	}
	if !containsNodeKind(contract.To, to) {
		return fmt.Errorf("%s to kind %q is not allowed (edge %q -> %q at %s:%d:%d)", edge.Kind, to, edge.From, edge.To, edge.SourceFile, edge.Line, edge.SourceCol)
	}
	return nil
}

// ValidateAll validates every extracted edge with a registered semantic contract.
func ValidateAll(result *basetypes.ExtractionResult) error {
	for index, edge := range result.Edges {
		if err := Validate(result, edge); err != nil {
			return fmt.Errorf("edge[%d]: %w", index, err)
		}
	}
	return nil
}

// ValidateParameterOwnership requires every formal parameter to have one canonical owner.
func ValidateParameterOwnership(nodes []*basetypes.Node, edges []*basetypes.Edge) error {
	parameters := make(map[string]struct{})
	for _, node := range nodes {
		if node != nil && node.Kind == basetypes.KindParam {
			parameters[node.ID] = struct{}{}
		}
	}
	owners := make(map[string]map[string]struct{})
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		_, isParameter := parameters[edge.From]
		if edge.Kind == basetypes.EdgeMemberOf && isParameter {
			return fmt.Errorf("parameter %q uses forbidden member_of ownership", edge.From)
		}
		if edge.Kind == basetypes.EdgeParamOf && isParameter {
			if owners[edge.From] == nil {
				owners[edge.From] = make(map[string]struct{})
			}
			owners[edge.From][edge.To] = struct{}{}
		}
	}
	for parameterID := range parameters {
		if len(owners[parameterID]) != 1 {
			return fmt.Errorf("parameter %q has %d param_of owners, want exactly one", parameterID, len(owners[parameterID]))
		}
	}
	return nil
}

func containsNodeKind(kinds []basetypes.NodeKind, want basetypes.NodeKind) bool {
	for _, kind := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}
