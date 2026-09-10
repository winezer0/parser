package basetypes

import (
	"fmt"
	"sort"
)

// EdgeSemanticContract describes the allowed endpoint kinds for one edge kind.
type EdgeSemanticContract struct {
	From []NodeKind
	To   []NodeKind
}

var edgeSemanticContracts = map[EdgeKind]EdgeSemanticContract{
	EdgeImports:                {From: []NodeKind{KindFile, KindPackage}, To: []NodeKind{KindImport}},
	EdgeReExports:              {From: []NodeKind{KindFile, KindPackage}, To: []NodeKind{KindImport}},
	EdgeContains:               {From: []NodeKind{KindFile, KindPackage, KindType, KindInterface}, To: allSymbolNodeKinds()},
	EdgeDefines:                {From: []NodeKind{KindFile, KindPackage, KindType, KindInterface}, To: append(allSymbolNodeKinds(), KindPackage)},
	EdgeCalls:                  {From: []NodeKind{KindFile, KindPackage, KindFunction, KindMethod, KindClosure, KindMacro}, To: []NodeKind{KindFunction, KindMethod, KindClosure, KindType, KindInterface, KindMacro}},
	EdgeInstantiates:           {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindType, KindInterface}},
	EdgeImplements:             {From: []NodeKind{KindType}, To: []NodeKind{KindInterface, KindType}},
	EdgeExtends:                {From: []NodeKind{KindType, KindInterface, KindGenericParam}, To: []NodeKind{KindFunction, KindMethod, KindType, KindInterface, KindGenericParam}},
	EdgeMemberOf:               {From: []NodeKind{KindMethod, KindField, KindGenericParam, KindLocal, KindVariable, KindConstant, KindClosure, KindEnumMember}, To: []NodeKind{KindFunction, KindMethod, KindType, KindInterface, KindTable, KindClosure}},
	EdgeReads:                  {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindFunction, KindMethod, KindType, KindInterface, KindField, KindVariable, KindLocal, KindParam, KindConstant, KindColumn, KindConfigKey}},
	EdgeWrites:                 {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindField, KindVariable, KindLocal, KindParam, KindConstant, KindColumn, KindConfigKey}},
	EdgeParamOf:                {From: []NodeKind{KindParam, KindGenericParam}, To: []NodeKind{KindFunction, KindMethod, KindClosure, KindType, KindInterface}},
	EdgeReturns:                {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindType, KindInterface, KindGenericParam}},
	EdgeTypedAs:                {From: []NodeKind{KindFunction, KindMethod, KindParam, KindField, KindLocal, KindVariable, KindConstant, KindGenericParam}, To: []NodeKind{KindType, KindInterface, KindGenericParam}},
	EdgeTypeCandidate:          {From: []NodeKind{KindFunction, KindMethod, KindParam, KindField, KindLocal, KindVariable, KindConstant}, To: []NodeKind{KindType, KindInterface, KindGenericParam}},
	EdgeValueFlow:              {From: valueFlowNodeKinds(), To: valueFlowNodeKinds()},
	EdgeArgOf:                  {From: valueFlowNodeKinds(), To: []NodeKind{KindParam, KindFunction, KindMethod, KindType}},
	EdgeReturnsTo:              {From: append(valueFlowNodeKinds(), KindParam), To: append(valueFlowNodeKinds(), KindParam)},
	EdgeSends:                  {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindVariable, KindLocal, KindField, KindParam}},
	EdgeRecvs:                  {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindVariable, KindLocal, KindField, KindParam}},
	EdgeCaptures:               {From: []NodeKind{KindClosure}, To: []NodeKind{KindLocal, KindVariable, KindField, KindParam}},
	EdgeSpawns:                 {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindClosure, KindFunction, KindMethod}},
	EdgeThrows:                 {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindType, KindInterface}},
	EdgeEmits:                  {From: []NodeKind{KindFile, KindPackage, KindType, KindInterface, KindFunction, KindMethod}, To: []NodeKind{KindEvent, KindString, KindContract, KindFunction, KindMethod}},
	EdgeRouteToHandler:         {From: []NodeKind{KindEvent, KindContract}, To: []NodeKind{KindFunction, KindMethod, KindClosure}},
	EdgeMethodDispatchTo:       {From: []NodeKind{KindMethod}, To: []NodeKind{KindMethod}},
	EdgeReadsConfig:            {From: []NodeKind{KindFunction, KindMethod, KindType, KindInterface}, To: []NodeKind{KindConfigKey}},
	EdgeModelsTable:            {From: []NodeKind{KindType}, To: []NodeKind{KindTable}},
	EdgeQueries:                {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindTable}},
	EdgeAliases:                {From: []NodeKind{KindType}, To: []NodeKind{KindType, KindInterface}},
	EdgeComposes:               {From: []NodeKind{KindType, KindInterface}, To: []NodeKind{KindType, KindInterface, KindGenericParam}},
	EdgeReferences:             {From: append(valueFlowNodeKinds(), KindFile, KindPackage), To: allSymbolNodeKinds()},
	EdgeProvides:               {From: []NodeKind{KindFile, KindPackage, KindFunction, KindMethod, KindClosure, KindType, KindInterface}, To: []NodeKind{KindEvent, KindContract, KindConfigKey, KindTable, KindResource, KindString, KindType, KindInterface}},
	EdgeConsumes:               {From: []NodeKind{KindFile, KindPackage, KindFunction, KindMethod, KindType, KindInterface}, To: []NodeKind{KindEvent, KindContract, KindConfigKey, KindTable, KindResource, KindString, KindType, KindInterface}},
	EdgeMatches:                {From: []NodeKind{KindContract}, To: []NodeKind{KindContract}},
	EdgeAnnotated:              {From: allSymbolNodeKinds(), To: []NodeKind{KindString, KindType, KindInterface}},
	EdgeTests:                  {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindFunction, KindMethod, KindType}},
	EdgeFrameworkEntry:         {From: []NodeKind{KindString, KindEvent, KindContract}, To: []NodeKind{KindFile, KindPackage, KindFunction, KindMethod, KindType}},
	EdgeAccessesField:          {From: []NodeKind{KindFunction, KindMethod, KindClosure}, To: []NodeKind{KindField}},
	EdgeListensOn:              {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindEvent}},
	EdgeRendersChild:           {From: []NodeKind{KindType, KindInterface, KindFunction, KindMethod}, To: []NodeKind{KindType, KindInterface}},
	EdgeGeneratedBy:            {From: []NodeKind{KindFile}, To: []NodeKind{KindFile}},
	EdgeWritesConfig:           {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindConfigKey}},
	EdgeReadsEnv:               {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindConfigKey}},
	EdgeUsesEnv:                {From: []NodeKind{KindResource, KindModule}, To: []NodeKind{KindConfigKey}},
	EdgeTogglesFlag:            {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindFlag}},
	EdgeReadsCol:               {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindColumn}},
	EdgeWritesCol:              {From: []NodeKind{KindFunction, KindMethod}, To: []NodeKind{KindColumn}},
	EdgeConfigures:             {From: []NodeKind{KindResource, KindModule}, To: []NodeKind{KindResource}},
	EdgeMounts:                 {From: []NodeKind{KindResource, KindModule}, To: []NodeKind{KindResource}},
	EdgeExposes:                {From: []NodeKind{KindResource, KindImage}, To: []NodeKind{KindString}},
	EdgeDependsOn:              {From: []NodeKind{KindFile, KindPackage, KindModule, KindResource, KindTable, KindType}, To: []NodeKind{KindFile, KindPackage, KindModule, KindResource, KindTable, KindType, KindImage}},
	EdgeDependsOnModule:        {From: []NodeKind{KindFile, KindPackage, KindImport}, To: []NodeKind{KindModule}},
	EdgePackageWorkspaceMember: {From: []NodeKind{KindPackage}, To: []NodeKind{KindFile, KindPackage}},
}

func allSymbolNodeKinds() []NodeKind {
	return []NodeKind{KindFunction, KindMethod, KindType, KindInterface, KindVariable, KindImport, KindField, KindConstant, KindEnumMember, KindParam, KindClosure, KindLocal, KindGenericParam, KindConfigKey, KindTable, KindColumn, KindEvent, KindContract, KindString, KindMacro}
}

func valueFlowNodeKinds() []NodeKind {
	return []NodeKind{KindFunction, KindMethod, KindClosure, KindParam, KindField, KindVariable, KindConstant, KindLocal, KindType, KindString}
}

// EdgeSemanticContractFor returns the endpoint contract for an edge kind.
func EdgeSemanticContractFor(kind EdgeKind) (EdgeSemanticContract, bool) {
	contract, ok := edgeSemanticContracts[kind]
	return contract, ok
}

// UncontractedEdgeKinds returns distinct edge kinds without a semantic contract.
func UncontractedEdgeKinds(edges []*Edge) []EdgeKind {
	seen := make(map[EdgeKind]struct{})
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		if _, ok := edgeSemanticContracts[edge.Kind]; !ok {
			seen[edge.Kind] = struct{}{}
		}
	}
	result := make([]EdgeKind, 0, len(seen))
	for kind := range seen {
		result = append(result, kind)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// ValidateEdgeSemanticContract checks endpoint kinds and direction for a canonical edge.
func ValidateEdgeSemanticContract(edge *Edge) error {
	if edge == nil {
		return fmt.Errorf("edge is nil")
	}
	contract, ok := EdgeSemanticContractFor(edge.Kind)
	if !ok {
		return nil
	}
	from := ToNodeFromID(edge.From)
	to := ToNodeFromID(edge.To)
	if !containsNodeKind(contract.From, from.NodeKind) {
		return fmt.Errorf("%s from kind %q is not allowed", edge.Kind, from.NodeKind)
	}
	// Dynamic languages may only identify an external package boundary for a
	// dynamic call. In that case KindImport is a synthetic external callable
	// placeholder, not an import declaration.
	if edge.Kind == EdgeCalls && to.NodeKind == KindImport && edge.Meta != nil {
		if _, ok := edge.Meta[MetaDynShape]; ok {
			return nil
		}
	}
	if !containsNodeKind(contract.To, to.NodeKind) {
		return fmt.Errorf("%s to kind %q is not allowed", edge.Kind, to.NodeKind)
	}
	return nil
}

// ValidateEdgeSemanticContracts validates every edge with a registered semantic contract.
// The first failing edge is returned with its position so callers can report the
// language output that violated the graph invariant.
func ValidateEdgeSemanticContracts(edges []*Edge) error {
	for index, edge := range edges {
		if err := ValidateEdgeSemanticContract(edge); err != nil {
			return fmt.Errorf("edge[%d]: %w", index, err)
		}
	}
	return nil
}

// ValidateParameterOwnership requires every formal parameter to have one canonical owner.
func ValidateParameterOwnership(nodes []*Node, edges []*Edge) error {
	parameters := make(map[string]struct{})
	for _, node := range nodes {
		if node != nil && node.Kind == KindParam {
			parameters[node.ID] = struct{}{}
		}
	}
	owners := make(map[string]map[string]struct{})
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		_, isParameter := parameters[edge.From]
		if edge.Kind == EdgeMemberOf && isParameter {
			return fmt.Errorf("parameter %q uses forbidden member_of ownership", edge.From)
		}
		if edge.Kind == EdgeParamOf && isParameter {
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

func containsNodeKind(kinds []NodeKind, want NodeKind) bool {
	for _, kind := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}
