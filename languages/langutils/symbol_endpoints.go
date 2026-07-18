package langutils

import "github.com/winezer0/parser/basetypes"

type symbolEndpointKey struct {
	kind     basetypes.NodeKind
	name     string
	typeName string
	language string
}

type symbolEndpointIndex struct {
	ids       map[symbolEndpointKey]string
	ambiguous map[symbolEndpointKey]bool
}

// ResolveFileSymbolEndpoints ??????????????????????? ID?
// ?? em ??????????????????????????
func ResolveFileSymbolEndpoints(em *basetypes.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	index := buildSymbolEndpointIndex(em)
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		edge.From = resolveSymbolEndpoint(edge.From, index)
		edge.To = resolveSymbolEndpoint(edge.To, index)
	}
}

// MarkResolverOwnedUnresolvedEdges ?? parser ??????????????
// ?? result ???????????????????? Meta ???????????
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
		if _, ok := edge.Meta[basetypes.MetaResolverScope]; !ok {
			edge.Meta[basetypes.MetaResolverScope] = basetypes.ResolverScopeCodeIndex
		}
		if _, ok := edge.Meta[basetypes.MetaResolverReason]; !ok {
			edge.Meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonCrossFileOrDynamic
		}
	}
}

func buildSymbolEndpointIndex(em *basetypes.NodeEmitter) *symbolEndpointIndex {
	index := &symbolEndpointIndex{ids: map[symbolEndpointKey]string{}, ambiguous: map[symbolEndpointKey]bool{}}
	for _, node := range em.Result.Nodes {
		if !isCurrentFileSymbol(node, em.FilePath) {
			continue
		}
		key := symbolEndpointKey{kind: node.Kind, name: node.Name, typeName: node.TypeName, language: node.Language}
		if key.name == "" {
			continue
		}
		if prev, ok := index.ids[key]; ok && prev != node.ID {
			index.ambiguous[key] = true
			continue
		}
		index.ids[key] = node.ID
	}
	return index
}

func resolveSymbolEndpoint(id string, index *symbolEndpointIndex) string {
	if id == "" || index == nil || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ParseToNode(id)
	if !isResolvableSymbolKind(tn.NodeKind) || tn.Name == "" {
		return id
	}
	key := symbolEndpointKey{kind: tn.NodeKind, name: tn.Name, typeName: tn.TypeName, language: tn.Language}
	if index.ambiguous[key] {
		return id
	}
	if next := index.ids[key]; next != "" {
		return next
	}
	return id
}

func edgeNeedsResolver(edge *basetypes.Edge) bool {
	return endpointNeedsResolver(edge.From) || endpointNeedsResolver(edge.To)
}

func endpointNeedsResolver(id string) bool {
	if !basetypes.IsUnresolvedTarget(id) {
		return false
	}
	tn := basetypes.ParseToNode(id)
	return isResolverOwnedKind(tn.NodeKind)
}

func isCurrentFileSymbol(node *basetypes.Node, filePath string) bool {
	if node == nil || node.ID == "" || !basetypes.IsResolvedTarget(node.ID) {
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
		basetypes.KindConstant:
		return true
	}
	return false
}

func isResolverOwnedKind(kind basetypes.NodeKind) bool {
	switch kind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindType,
		basetypes.KindInterface, basetypes.KindField, basetypes.KindImport:
		return true
	}
	return false
}
