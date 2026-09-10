package basetypes

// RelationFamily groups atomic edge kinds for query selection.
type RelationFamily string

const (
	RelationStructural     RelationFamily = "structural"
	RelationExecution      RelationFamily = "execution"
	RelationAccess         RelationFamily = "access"
	RelationType           RelationFamily = "type"
	RelationDataFlow       RelationFamily = "data_flow"
	RelationContract       RelationFamily = "contract"
	RelationEvent          RelationFamily = "event"
	RelationConfiguration  RelationFamily = "configuration"
	RelationDatabase       RelationFamily = "database"
	RelationInfrastructure RelationFamily = "infrastructure"
	RelationAnalysis       RelationFamily = "analysis"
)

// RelationLayer identifies whether an edge records parser evidence or a
// normalized contract binding.
type RelationLayer string

const (
	RelationLayerFact     RelationLayer = "fact"
	RelationLayerContract RelationLayer = "contract"
)

// RelationDescriptor is the single classification record for an EdgeKind.
// Edge.Kind remains the authoritative atomic relation identifier.
type RelationDescriptor struct {
	Family RelationFamily
	Layer  RelationLayer
}

var relationDescriptorsByEdgeKind = map[EdgeKind]RelationDescriptor{
	EdgeImports:      {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeReExports:    {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeContains:     {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeDefines:      {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeReferences:   {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeMemberOf:     {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeParamOf:      {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeAnnotated:    {Family: RelationStructural, Layer: RelationLayerFact},
	EdgeRendersChild: {Family: RelationStructural, Layer: RelationLayerFact},

	EdgeCalls:            {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeInstantiates:     {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeSpawns:           {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeFrameworkEntry:   {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeRouteToHandler:   {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeMethodDispatchTo: {Family: RelationExecution, Layer: RelationLayerFact},
	EdgeThrows:           {Family: RelationExecution, Layer: RelationLayerFact},

	EdgeReads:         {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeWrites:        {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeAccessesField: {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeReadsConfig:   {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeWritesConfig:  {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeReadsEnv:      {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeUsesEnv:       {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeReadsCol:      {Family: RelationAccess, Layer: RelationLayerFact},
	EdgeWritesCol:     {Family: RelationAccess, Layer: RelationLayerFact},

	EdgeImplements:    {Family: RelationType, Layer: RelationLayerFact},
	EdgeExtends:       {Family: RelationType, Layer: RelationLayerFact},
	EdgeComposes:      {Family: RelationType, Layer: RelationLayerFact},
	EdgeAliases:       {Family: RelationType, Layer: RelationLayerFact},
	EdgeTypedAs:       {Family: RelationType, Layer: RelationLayerFact},
	EdgeReturns:       {Family: RelationType, Layer: RelationLayerFact},
	EdgeTypeCandidate: {Family: RelationType, Layer: RelationLayerFact},

	EdgeCaptures:  {Family: RelationDataFlow, Layer: RelationLayerFact},
	EdgeSends:     {Family: RelationDataFlow, Layer: RelationLayerFact},
	EdgeRecvs:     {Family: RelationDataFlow, Layer: RelationLayerFact},
	EdgeValueFlow: {Family: RelationDataFlow, Layer: RelationLayerFact},
	EdgeArgOf:     {Family: RelationDataFlow, Layer: RelationLayerFact},
	EdgeReturnsTo: {Family: RelationDataFlow, Layer: RelationLayerFact},

	EdgeProvides:  {Family: RelationContract, Layer: RelationLayerContract},
	EdgeConsumes:  {Family: RelationContract, Layer: RelationLayerContract},
	EdgeMatches:   {Family: RelationContract, Layer: RelationLayerContract},
	EdgeEmits:     {Family: RelationEvent, Layer: RelationLayerFact},
	EdgeListensOn: {Family: RelationEvent, Layer: RelationLayerFact},
	EdgeTests:     {Family: RelationAnalysis, Layer: RelationLayerFact},
	EdgeCoveredBy: {Family: RelationAnalysis, Layer: RelationLayerFact},

	EdgeTogglesFlag: {Family: RelationConfiguration, Layer: RelationLayerFact},

	EdgeQueries:     {Family: RelationDatabase, Layer: RelationLayerFact},
	EdgeModelsTable: {Family: RelationDatabase, Layer: RelationLayerFact},

	EdgeConfigures:             {Family: RelationInfrastructure, Layer: RelationLayerFact},
	EdgeMounts:                 {Family: RelationInfrastructure, Layer: RelationLayerFact},
	EdgeExposes:                {Family: RelationInfrastructure, Layer: RelationLayerFact},
	EdgeDependsOn:              {Family: RelationInfrastructure, Layer: RelationLayerFact},
	EdgeDependsOnModule:        {Family: RelationInfrastructure, Layer: RelationLayerFact},
	EdgePackageWorkspaceMember: {Family: RelationInfrastructure, Layer: RelationLayerFact},

	EdgeOwns:        {Family: RelationAnalysis, Layer: RelationLayerFact},
	EdgeAuthored:    {Family: RelationAnalysis, Layer: RelationLayerFact},
	EdgeLicensedAs:  {Family: RelationAnalysis, Layer: RelationLayerFact},
	EdgeGeneratedBy: {Family: RelationAnalysis, Layer: RelationLayerFact},
}

var knownEdgeKinds = []EdgeKind{
	EdgeImports, EdgeReExports, EdgeContains, EdgeDefines, EdgeCalls,
	EdgeInstantiates, EdgeImplements, EdgeExtends, EdgeReferences, EdgeMemberOf,
	EdgeProvides, EdgeConsumes, EdgeMatches, EdgeAnnotated, EdgeTests,
	EdgeFrameworkEntry, EdgeReads, EdgeWrites, EdgeThrows, EdgeParamOf, EdgeReturns,
	EdgeTypedAs, EdgeTypeCandidate, EdgeCaptures, EdgeSpawns, EdgeSends, EdgeRecvs, EdgeValueFlow,
	EdgeArgOf, EdgeReturnsTo, EdgeOwns, EdgeAuthored, EdgeCoveredBy, EdgeAliases,
	EdgeComposes, EdgeLicensedAs,
	EdgeReadsConfig, EdgeWritesConfig, EdgeReadsEnv, EdgeUsesEnv, EdgeTogglesFlag,
	EdgeAccessesField, EdgeEmits, EdgeListensOn, EdgeRouteToHandler, EdgeMethodDispatchTo,
	EdgeRendersChild, EdgeGeneratedBy, EdgeQueries, EdgeReadsCol,
	EdgeWritesCol, EdgeModelsTable, EdgeConfigures, EdgeMounts, EdgeExposes, EdgeDependsOn,
	EdgeDependsOnModule, EdgePackageWorkspaceMember,
}

// KnownEdgeKinds returns all defined edge kinds in deterministic declaration order.
func KnownEdgeKinds() []EdgeKind {
	return append([]EdgeKind(nil), knownEdgeKinds...)
}

// DescribeRelation returns the unique classification of an atomic edge kind.
func DescribeRelation(kind EdgeKind) (RelationDescriptor, bool) {
	descriptor, ok := relationDescriptorsByEdgeKind[kind]
	return descriptor, ok
}

// KnownRelationFamilies returns supported family selectors in stable order.
func KnownRelationFamilies() []RelationFamily {
	return []RelationFamily{
		RelationStructural, RelationExecution, RelationAccess, RelationType,
		RelationDataFlow, RelationContract, RelationEvent, RelationConfiguration,
		RelationDatabase, RelationInfrastructure, RelationAnalysis,
	}
}

// IsKnownRelationFamily reports whether family is a supported selector value.
func IsKnownRelationFamily(family RelationFamily) bool {
	for _, known := range KnownRelationFamilies() {
		if family == known {
			return true
		}
	}
	return false
}

// EdgeKindsForFamilies expands family selectors through the relation catalog.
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
		descriptor, ok := DescribeRelation(kind)
		if ok {
			if _, selected := selected[descriptor.Family]; selected {
				result = append(result, kind)
			}
		}
	}
	return result
}

// KnownRelationLayers returns supported layer selectors in stable order.
func KnownRelationLayers() []RelationLayer {
	return []RelationLayer{RelationLayerFact, RelationLayerContract}
}

// IsKnownRelationLayer reports whether layer is a supported selector value.
func IsKnownRelationLayer(layer RelationLayer) bool {
	for _, known := range KnownRelationLayers() {
		if layer == known {
			return true
		}
	}
	return false
}

// EdgeKindsForLayers expands layer selectors through the relation catalog.
func EdgeKindsForLayers(layers []RelationLayer) []EdgeKind {
	if len(layers) == 0 {
		return nil
	}
	selected := make(map[RelationLayer]struct{}, len(layers))
	for _, layer := range layers {
		selected[layer] = struct{}{}
	}
	result := make([]EdgeKind, 0)
	for _, kind := range knownEdgeKinds {
		descriptor, ok := DescribeRelation(kind)
		if ok {
			if _, selected := selected[descriptor.Layer]; selected {
				result = append(result, kind)
			}
		}
	}
	return result
}
