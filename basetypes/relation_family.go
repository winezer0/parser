package basetypes

// RelationFamily is a query-oriented classification of atomic EdgeKind values.
// It is not serialized and must not replace EdgeKind on persisted edges.
type RelationFamily string

const (
	RelationStructural     RelationFamily = "structural"
	RelationExecution      RelationFamily = "execution"
	RelationAccess         RelationFamily = "access"
	RelationType           RelationFamily = "type"
	RelationDataFlow       RelationFamily = "data_flow"
	RelationContract       RelationFamily = "contract"
	RelationConfiguration  RelationFamily = "configuration"
	RelationDatabase       RelationFamily = "database"
	RelationInfrastructure RelationFamily = "infrastructure"
	RelationAnalysis       RelationFamily = "analysis"
)

// relationFamilyByEdgeKind is the canonical primary-family mapping.
// An edge has one primary family so family filtering never duplicates an edge.
// Specialized callers can continue to filter the atomic EdgeKind directly when
// they need a secondary interpretation.
var relationFamilyByEdgeKind = map[EdgeKind]RelationFamily{
	EdgeImports:      RelationStructural,
	EdgeReExports:    RelationStructural,
	EdgeContains:     RelationStructural,
	EdgeDefines:      RelationStructural,
	EdgeReferences:   RelationStructural,
	EdgeMemberOf:     RelationStructural,
	EdgeParamOf:      RelationStructural,
	EdgeAnnotated:    RelationStructural,
	EdgeRendersChild: RelationStructural,

	EdgeCalls:           RelationExecution,
	EdgeInstantiates:    RelationExecution,
	EdgeSpawns:          RelationExecution,
	EdgeExecutesProcess: RelationExecution,
	EdgeFrameworkEntry:  RelationExecution,
	EdgeRouteDispatches: RelationExecution,
	EdgeDispatchesTo:    RelationExecution,
	EdgeOverrides:       RelationExecution,
	EdgeThrows:          RelationExecution,

	EdgeReads:         RelationAccess,
	EdgeWrites:        RelationAccess,
	EdgeAccessesField: RelationAccess,
	EdgeReadsConfig:   RelationAccess,
	EdgeWritesConfig:  RelationAccess,
	EdgeReadsEnv:      RelationAccess,
	EdgeUsesEnv:       RelationAccess,
	EdgeReadsCol:      RelationAccess,
	EdgeWritesCol:     RelationAccess,

	EdgeImplements: RelationType,
	EdgeExtends:    RelationType,
	EdgeComposes:   RelationType,
	EdgeAliases:    RelationType,
	EdgeTypedAs:    RelationType,
	EdgeReturns:    RelationType,

	EdgeCaptures:  RelationDataFlow,
	EdgeSends:     RelationDataFlow,
	EdgeRecvs:     RelationDataFlow,
	EdgeValueFlow: RelationDataFlow,
	EdgeArgOf:     RelationDataFlow,
	EdgeReturnsTo: RelationDataFlow,

	EdgeProvides:      RelationContract,
	EdgeConsumes:      RelationContract,
	EdgeMatches:       RelationContract,
	EdgeBridges:       RelationContract,
	EdgeEmits:         RelationContract,
	EdgeListensOn:     RelationContract,
	EdgeProducesTopic: RelationContract,
	EdgeConsumesTopic: RelationContract,
	EdgeTests:         RelationContract,
	EdgeCoveredBy:     RelationContract,

	EdgeTogglesFlag: RelationConfiguration,

	EdgeQueries:     RelationDatabase,
	EdgeModelsTable: RelationDatabase,

	EdgeConfigures:             RelationInfrastructure,
	EdgeMounts:                 RelationInfrastructure,
	EdgeExposes:                RelationInfrastructure,
	EdgeDependsOn:              RelationInfrastructure,
	EdgeDependsOnModule:        RelationInfrastructure,
	EdgePackageWorkspaceMember: RelationInfrastructure,

	EdgeOwns:                RelationAnalysis,
	EdgeAuthored:            RelationAnalysis,
	EdgeLicensedAs:          RelationAnalysis,
	EdgeSimilarTo:           RelationAnalysis,
	EdgeSemanticallyRelated: RelationAnalysis,
	EdgeCoChange:            RelationAnalysis,
	EdgeCrossRepoCalls:      RelationAnalysis,
	EdgeCrossRepoImplements: RelationAnalysis,
	EdgeCrossRepoExtends:    RelationAnalysis,
	EdgeGeneratedBy:         RelationAnalysis,
}

// knownEdgeKinds is kept in stable order for deterministic family expansion.
var knownEdgeKinds = []EdgeKind{
	EdgeImports, EdgeReExports, EdgeContains, EdgeDefines, EdgeCalls,
	EdgeInstantiates, EdgeImplements, EdgeExtends, EdgeReferences, EdgeMemberOf,
	EdgeProvides, EdgeConsumes, EdgeMatches, EdgeBridges, EdgeAnnotated, EdgeTests,
	EdgeFrameworkEntry, EdgeReads, EdgeWrites, EdgeThrows, EdgeParamOf, EdgeReturns,
	EdgeTypedAs, EdgeCaptures, EdgeSpawns, EdgeSends, EdgeRecvs, EdgeValueFlow,
	EdgeArgOf, EdgeReturnsTo, EdgeOwns, EdgeAuthored, EdgeCoveredBy, EdgeAliases,
	EdgeComposes, EdgeOverrides, EdgeLicensedAs, EdgeSimilarTo, EdgeSemanticallyRelated,
	EdgeCoChange, EdgeCrossRepoCalls, EdgeCrossRepoImplements, EdgeCrossRepoExtends,
	EdgeReadsConfig, EdgeWritesConfig, EdgeReadsEnv, EdgeUsesEnv, EdgeTogglesFlag, EdgeExecutesProcess,
	EdgeAccessesField, EdgeEmits, EdgeListensOn, EdgeRouteDispatches, EdgeDispatchesTo, EdgeProducesTopic,
	EdgeConsumesTopic, EdgeRendersChild, EdgeGeneratedBy, EdgeQueries, EdgeReadsCol,
	EdgeWritesCol, EdgeModelsTable, EdgeConfigures, EdgeMounts, EdgeExposes, EdgeDependsOn,
	EdgeDependsOnModule, EdgePackageWorkspaceMember,
}

// KnownEdgeKinds returns all defined edge kinds in deterministic declaration order.
func KnownEdgeKinds() []EdgeKind {
	return append([]EdgeKind(nil), knownEdgeKinds...)
}

// EdgeKindFamily returns the primary relation family for kind.
// It returns the empty string for an unknown or future EdgeKind.
func EdgeKindFamily(kind EdgeKind) RelationFamily {
	return relationFamilyByEdgeKind[kind]
}

// KnownRelationFamilies returns all supported relation families in stable order.
func KnownRelationFamilies() []RelationFamily {
	return []RelationFamily{
		RelationStructural,
		RelationExecution,
		RelationAccess,
		RelationType,
		RelationDataFlow,
		RelationContract,
		RelationConfiguration,
		RelationDatabase,
		RelationInfrastructure,
		RelationAnalysis,
	}
}

// IsKnownRelationFamily reports whether family is a supported selector value.
// Callers can use it to diagnose configuration typos before expanding a query.
func IsKnownRelationFamily(family RelationFamily) bool {
	switch family {
	case RelationStructural, RelationExecution, RelationAccess, RelationType,
		RelationDataFlow, RelationContract, RelationConfiguration, RelationDatabase,
		RelationInfrastructure, RelationAnalysis:
		return true
	default:
		return false
	}
}

// EdgeKindsForFamilies expands family selectors to atomic edge kinds.
// Unknown families produce no edge kinds. Results are deterministic and unique.
func EdgeKindsForFamilies(families []RelationFamily) []EdgeKind {
	if len(families) == 0 {
		return nil
	}
	selected := make(map[RelationFamily]struct{}, len(families))
	for _, family := range families {
		selected[family] = struct{}{}
	}
	result := make([]EdgeKind, 0)
	for _, kind := range knownEdgeKinds {
		if _, ok := selected[relationFamilyByEdgeKind[kind]]; ok {
			result = append(result, kind)
		}
	}
	return result
}
