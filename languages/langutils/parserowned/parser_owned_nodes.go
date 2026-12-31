package parserowned

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

type parserOwnedNodeMaterializer struct {
	em      *tsemitter.NodeEmitter
	seen    map[string]bool
	consts  map[string]bool
	created map[string]string
}

type materializationResult struct {
	ID       string
	Resolved bool
	Evidence system.EvidenceSource
	Target   basetypes.ToNode
}

// MaterializeParserOwnedEndpoints Materializes the unresolved endpoints that the parser can provably own.
// Only single-file determinable facts such as built-in types/functions, standard library symbols, and literal constants are processed; cross-file and dynamic targets must remain unresolved and handed over to the resolver.
func MaterializeParserOwnedEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	m := newParserOwnedNodeMaterializer(em)
	for _, edge := range em.Result.Edges {
		if edge == nil || dynamicdispatch.IsEdge(edge) {
			continue
		}
		edge.SetSourceID(m.materializeSourceEndpoint(edge))
		result := m.materializeTargetEndpoint(edge)
		edge.SetTargetID(result.ID)
		if result.Resolved {
			applySystemResolutionEvidence(edge, result.Evidence, result.Target)
		}
	}
	for _, node := range em.Result.Nodes {
		system.AnnotateNodeAvailability(node)
	}
}

func newParserOwnedNodeMaterializer(em *tsemitter.NodeEmitter) *parserOwnedNodeMaterializer {
	m := &parserOwnedNodeMaterializer{
		em:      em,
		seen:    map[string]bool{},
		consts:  map[string]bool{},
		created: map[string]string{},
	}
	for _, node := range em.Result.Nodes {
		if node != nil && node.ID != "" {
			m.seen[node.ID] = true
		}
	}
	for _, c := range em.Result.ConstValues {
		if c != nil && c.NodeID != "" {
			m.consts[c.NodeID] = true
		}
	}
	return m
}

func (m *parserOwnedNodeMaterializer) materializeSourceEndpoint(edge *basetypes.Edge) string {
	target, unresolved := edge.UnresolvedSourceInfo()
	if !unresolved {
		return edge.From
	}
	source := *edge
	source.Meta = make(map[string]any, len(edge.Meta))
	for key, value := range edge.Meta {
		if key != basetypes.MetaImportShadowed {
			source.Meta[key] = value
		}
	}
	return m.materializeUnresolvedEndpoint(&source, target).ID
}

func (m *parserOwnedNodeMaterializer) materializeTargetEndpoint(edge *basetypes.Edge) materializationResult {
	if edge.To == "" {
		return materializationResult{}
	}
	if target, unresolved := edge.UnresolvedTargetInfo(); unresolved {
		if edge.Meta[basetypes.MetaImportShadowed] == true {
			return materializationResult{ID: edge.To}
		}
		return m.materializeUnresolvedEndpoint(edge, target)
	}
	target := m.em.Result.EdgeTargetIdentity(edge)
	return m.materializeResolvedSystemEndpoint(edge.To, target, !m.seen[edge.To])
}

func (m *parserOwnedNodeMaterializer) materializeUnresolvedEndpoint(edge *basetypes.Edge, tn basetypes.ToNode) materializationResult {
	id := tn.ID
	if isImportedConstantEndpoint(edge, tn) {
		return materializationResult{ID: id}
	}
	if isCallContextEdge(edge.Kind) && m.hasSourceCallable(tn) {
		return materializationResult{ID: id}
	}
	tn, evidence := m.withSystemEvidence(tn)
	for _, rule := range parserOwnedRules {
		if rule.match(edge, tn, m.em.Language) {
			resolvedID := rule.build(m, edge, tn)
			resolved := rule.name != "constant" && resolvedID != "" && resolvedID != id
			return materializationResult{ID: resolvedID, Resolved: resolved, Evidence: evidence, Target: tn}
		}
	}
	return materializationResult{ID: id}
}

// hasSourceCallable defers same-file names to lexical callable resolution.
func (m *parserOwnedNodeMaterializer) hasSourceCallable(target basetypes.ToNode) bool {
	name := nonEmptyString(target.Method, target.Name)
	for _, node := range m.em.Result.Nodes {
		if node != nil && node.Name == name && node.FilePath != "" &&
			(node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal) {
			return true
		}
	}
	return false
}

func (m *parserOwnedNodeMaterializer) materializeResolvedSystemEndpoint(id string, tn basetypes.ToNode, createNode bool) materializationResult {
	decision := system.ValidateIdentity(system.SymbolIdentity{
		Language: tn.Language, Layer: tn.SystemLayer, Package: tn.PkgName,
		Receiver: tn.TypeName, Name: nonEmptyString(tn.Method, tn.Name), Kind: tn.NodeKind, Environment: m.em.SystemEnvironment(),
	})
	if !decision.Resolved() {
		return materializationResult{ID: id}
	}
	resolved := decision.Result
	if !createNode {
		return materializationResult{ID: id, Resolved: true, Evidence: resolved.Evidence, Target: tn}
	}
	node := m.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: id, Kind: resolved.Kind, Name: resolved.Name, Language: tn.Language, ArgCount: tn.ArgCount,
		PkgName: resolved.PackagePath, TypeName: resolved.ReceiverType, SystemLayer: resolved.Layer,
		ModuleClass: basetypes.ModuleStandardLibrary, ResolutionState: basetypes.ResolutionExternal,
		DeclarationOrigin: basetypes.DeclarationSynthetic,
	})
	node.FilePath = ""
	node.QualName = nonEmptyString(resolved.CanonicalName, system.CanonicalName(tn.Language, resolved.PackagePath, resolved.Name))
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return materializationResult{ID: node.ID, Resolved: true, Evidence: decision.Result.Evidence, Target: tn}
}

// withSystemEvidence attaches identity fields selected by the unified resolver.
func (m *parserOwnedNodeMaterializer) withSystemEvidence(tn basetypes.ToNode) (basetypes.ToNode, system.EvidenceSource) {
	if tn.PkgName != "" || m == nil || m.em == nil || m.em.Result == nil {
		return tn, ""
	}
	name := callsutils.BuiltinFunctionName(nonEmptyString(tn.Method, tn.Name))
	kind := tn.NodeKind
	if kind == basetypes.KindMethod {
		kind = basetypes.KindFunction
	}
	decision := system.Resolve(system.ResolveRequest{
		Language: nonEmptyString(tn.Language, m.em.Language), Name: catalogTypeBase(name), Kind: kind,
		Qualifier: tn.PkgName, Imports: m.em.Result.ImportBindingFacts, Runtime: m.em.RuntimeEnvironment(), Environment: m.em.SystemEnvironment(),
	})
	if decision.Resolved() && decision.Result.Layer == basetypes.SystemLayerBuiltin {
		return tn, decision.Result.Evidence
	}
	if decision.Resolved() && decision.Result.Layer == basetypes.SystemLayerStdlib {
		tn.PkgName = decision.Result.PackagePath
		tn.QualName = decision.Result.CanonicalName
		tn.SystemLayer = decision.Result.Layer
		return tn, decision.Result.Evidence
	}
	return tn, ""
}

func applySystemResolutionEvidence(edge *basetypes.Edge, source system.EvidenceSource, target basetypes.ToNode) {
	if edge == nil {
		return
	}
	edge.ResolutionEvidence |= basetypes.EvidenceSystemCatalog
	if edge.Origin == basetypes.OriginASTInferredFallback {
		edge.Origin = basetypes.OriginASTInferred
	}
	if isCallContextEdge(edge.Kind) && target.NodeKind == basetypes.KindFunction &&
		(source == system.EvidenceBuiltin || source == system.EvidenceIdentity && target.SystemLayer == basetypes.SystemLayerBuiltin) {
		if basetypes.OriginScore(edge.Origin) < basetypes.OriginScore(basetypes.OriginASTResolved) {
			edge.Origin = basetypes.OriginASTResolved
		}
		basetypes.ClearCandidateEvidence(edge)
		delete(edge.Meta, basetypes.MetaSynthetic)
		delete(edge.Meta, basetypes.MetaResolverReason)
	}
	switch source {
	case system.EvidenceImport:
		edge.ResolutionEvidence |= basetypes.EvidenceExplicitImport
	case system.EvidenceRuntime:
		edge.ResolutionEvidence |= basetypes.EvidenceRuntimeEnvironment
	case system.EvidenceTypeInference:
		edge.ResolutionEvidence |= basetypes.EvidenceReceiverType | basetypes.EvidenceTypeInference
	case system.EvidencePackageInference, system.EvidenceQualified:
		edge.ResolutionEvidence |= basetypes.EvidenceModuleBinding
	}
	if target.TypeName != "" {
		edge.ResolutionEvidence |= basetypes.EvidenceReceiverType | basetypes.EvidenceTypeInference
	}
	if target.PkgName != "" {
		edge.ResolutionEvidence |= basetypes.EvidenceModuleBinding
	}
}
