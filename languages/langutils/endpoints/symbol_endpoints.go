package endpoints

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

type symbolEndpointKey struct {
	kind     basetypes.NodeKind
	name     string
	typeName string
	language string
}

type symbolEndpointLooseKey struct {
	kind     basetypes.NodeKind
	name     string
	language string
}

type symbolEndpointIndex struct {
	nodes          map[symbolEndpointKey]*basetypes.Node
	ambiguous      map[symbolEndpointKey]bool
	looseNodes     map[symbolEndpointLooseKey]*basetypes.Node
	looseAmbiguous map[symbolEndpointLooseKey]bool
}

// ResolveFileSymbolEndpoints resolves same-file symbol endpoints on extracted edges.
func ResolveFileSymbolEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	index := buildSymbolEndpointIndex(em)
	for _, edge := range em.Result.Edges {
		if edge == nil || dynamicdispatch.IsEdge(edge) || lexicalCallableBlocked(edge, em.Result.LexicalIndex) {
			continue
		}
		source := em.Result.EdgeSourceIdentity(edge)
		if id := resolveSymbolEndpoint(source, index, em.Language, edge); id != "" {
			edge.SetSourceID(id)
		}
		if target, ok := edge.UnresolvedTargetInfo(); ok {
			if id := resolveSymbolEndpoint(target, index, em.Language, edge); id != "" {
				edge.SetTargetID(id)
			}
		}
	}
}

// MarkResolverOwnedUnresolvedEdges marks unresolved edges for downstream resolution.
func MarkResolverOwnedUnresolvedEdges(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	for _, edge := range result.Edges {
		if edge == nil || !edgeNeedsResolver(edge) {
			continue
		}
		if edge.Meta == nil {
			edge.Meta = map[string]any{}
		}
		if _, ok := edge.Meta[basetypes.MetaResolverReason]; !ok {
			edge.Meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonCrossFileOrDynamic
		}
	}
}

func buildSymbolEndpointIndex(em *tsemitter.NodeEmitter) *symbolEndpointIndex {
	index := &symbolEndpointIndex{
		nodes:          map[symbolEndpointKey]*basetypes.Node{},
		ambiguous:      map[symbolEndpointKey]bool{},
		looseNodes:     map[symbolEndpointLooseKey]*basetypes.Node{},
		looseAmbiguous: map[symbolEndpointLooseKey]bool{},
	}
	for _, node := range em.Result.Nodes {
		if !isCurrentFileSymbol(node, em.FilePath) {
			continue
		}
		language := nonEmptyString(node.Language, em.Language)
		key := symbolEndpointKey{kind: node.Kind, name: node.Name, typeName: node.TypeName, language: language}
		if key.name == "" {
			continue
		}
		if prev := index.nodes[key]; prev != nil && prev.ID != node.ID {
			index.ambiguous[key] = true
			continue
		}
		index.nodes[key] = node
		for _, looseKind := range compatibleEndpointKinds(node.Kind) {
			index.addLoose(symbolEndpointLooseKey{kind: looseKind, name: node.Name, language: language}, node)
		}
	}
	return index
}

func (idx *symbolEndpointIndex) addLoose(key symbolEndpointLooseKey, node *basetypes.Node) {
	if prev := idx.looseNodes[key]; prev != nil && prev.ID != node.ID {
		idx.looseAmbiguous[key] = true
		return
	}
	idx.looseNodes[key] = node
}

// resolveSymbolEndpoint returns the ID of a compatible declaration, leaving other endpoints intact.
func resolveSymbolEndpoint(tn basetypes.ToNode, index *symbolEndpointIndex, fallbackLang string, edge *basetypes.Edge) string {
	if tn.ID == "" || tn.IsResolved || !isResolvableSymbolKind(tn.NodeKind) || tn.Name == "" {
		return ""
	}
	if tn.NodeKind == basetypes.KindField && edge != nil && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverEvidence] == basetypes.ReceiverEvidenceNone {
		return ""
	}
	receiverType := symbolReceiverType(edge)
	key := symbolEndpointKey{
		kind:     tn.NodeKind,
		name:     tn.Name,
		typeName: nonEmptyString(tn.TypeName, receiverType),
		language: nonEmptyString(tn.Language, fallbackLang),
	}
	if index.ambiguous[key] {
		return ""
	}
	if next := index.nodes[key]; next != nil && callableSymbolCompatible(tn, next.IdentityTarget(), edge) {
		return next.ID
	}
	if (receiverType != "" || tn.TypeName != "") && isCallableSymbolKind(tn.NodeKind) {
		return ""
	}
	looseKey := symbolEndpointLooseKey{kind: tn.NodeKind, name: tn.Name, language: nonEmptyString(tn.Language, fallbackLang)}
	if index.looseAmbiguous[looseKey] {
		return ""
	}
	if next := index.looseNodes[looseKey]; next != nil && callableSymbolCompatible(tn, next.IdentityTarget(), edge) {
		return next.ID
	}
	return ""
}

// callableSymbolCompatible rejects incompatible arities and unproved function-to-method bindings.
func callableSymbolCompatible(target, candidate basetypes.ToNode, edge *basetypes.Edge) bool {
	if !isCallableSymbolKind(target.NodeKind) || !isCallableSymbolKind(candidate.NodeKind) {
		return true
	}
	packagePath := target.PkgName
	if packagePath == "" && edge != nil && edge.To == target.ID {
		packagePath, _ = edge.Meta[basetypes.MetaImportPath].(string)
	}
	if packagePath != "" && packagePath != candidate.PkgName {
		return false
	}
	arity := target.ArgCount
	if arity == nil && edge != nil && edge.Kind == basetypes.EdgeCalls {
		arity = edge.ArgCount
	}
	if arity != nil && candidate.ArgCount != nil && !arity.Intersects(*candidate.ArgCount) {
		return false
	}
	receiver := normalizeCallableReceiver(symbolReceiverType(edge))
	if candidate.NodeKind == basetypes.KindMethod && receiver != "" && receiver != implicitReceiverThis && receiver != implicitReceiverSelf && candidate.TypeName != "" && receiver != normalizeCallableReceiver(candidate.TypeName) {
		return false
	}
	if edge != nil && target.NodeKind == basetypes.KindFunction && candidate.NodeKind == basetypes.KindMethod && edge.Meta[basetypes.MetaCalleeTarget] != nil && symbolReceiverType(edge) == "" {
		return false
	}
	return true
}

func symbolReceiverType(edge *basetypes.Edge) string {
	if edge == nil || edge.Meta == nil {
		return ""
	}
	receiver, _ := edge.Meta[basetypes.MetaReceiverType].(string)
	return receiver
}

func isCallableSymbolKind(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindFunction || kind == basetypes.KindMethod
}

func compatibleEndpointKinds(nodeKind basetypes.NodeKind) []basetypes.NodeKind {
	switch nodeKind {
	case basetypes.KindFunction, basetypes.KindMethod:
		return []basetypes.NodeKind{basetypes.KindFunction, basetypes.KindMethod}
	case basetypes.KindType:
		return []basetypes.NodeKind{basetypes.KindType}
	case basetypes.KindInterface, basetypes.KindGenericParam:
		return []basetypes.NodeKind{basetypes.KindInterface, basetypes.KindType}
	}
	return nil
}

func edgeNeedsResolver(edge *basetypes.Edge) bool {
	if target, ok := edge.UnresolvedTargetInfo(); ok && isResolverOwnedKind(target.NodeKind) {
		return true
	}
	source := basetypes.ToNodeFromID(edge.From)
	return !source.IsResolved && isResolverOwnedKind(source.NodeKind)
}

func isCurrentFileSymbol(node *basetypes.Node, filePath string) bool {
	if node == nil || node.ID == "" || !basetypes.IsResolvedTarget(node.ID) && !node.HasNativeIdentity() {
		return false
	}
	if node.FilePath != "" && node.FilePath != filePath {
		return false
	}
	return isResolvableSymbolKind(node.Kind)
}

func isResolvableSymbolKind(kind basetypes.NodeKind) bool {
	switch kind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindType,
		basetypes.KindInterface, basetypes.KindField, basetypes.KindVariable,
		basetypes.KindConstant, basetypes.KindGenericParam:
		return true
	}
	return false
}

func isResolverOwnedKind(kind basetypes.NodeKind) bool {
	switch kind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindType,
		basetypes.KindInterface, basetypes.KindField:
		return true
	}
	return false
}
