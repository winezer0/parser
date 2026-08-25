package graphrelations

import "github.com/winezer0/parser/basetypes"

// EnsureRouteProvides derives authoritative handler-to-route Provides edges.
func EnsureRouteProvides(result *basetypes.ExtractionResult) {
	if result == nil || len(result.Nodes) == 0 {
		return
	}
	nodes := indexNodes(result.Nodes)
	deriveRouteHandlerProvides(result, nodes)
	DeduplicateProvides(result)
}

// DeduplicateProvides removes repeated logical Provides facts by From + To + Kind.
// The first edge position is preserved while stronger evidence is merged into it.
func DeduplicateProvides(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	result.Edges = DedupEdgesByLogicalIdentity(result.Edges, basetypes.EdgeProvides)
	result.NormalizeEdges()
}

func deriveRouteHandlerProvides(result *basetypes.ExtractionResult, nodes map[string]*basetypes.Node) {
	byName := make(map[string][]*basetypes.Node)
	for _, node := range result.Nodes {
		if node == nil || !isRouteHandlerNode(node) || node.Name == "" {
			continue
		}
		byName[node.Name] = append(byName[node.Name], node)
	}
	for _, route := range result.Nodes {
		if route == nil || !isRouteNode(route) {
			continue
		}
		if !routeProvidesAllowed(route) {
			continue
		}
		for _, handlerName := range routeHandlerNames(route.Meta) {
			handlers := sameFileRouteHandlers(byName[handlerName], route.FilePath)
			if len(handlers) != 1 {
				continue
			}
			handler := handlers[0]
			if hasRouteEdge(result.Edges, handler.ID, route.ID, basetypes.EdgeProvides) {
				continue
			}
			provides := basetypes.MakeEdge(handler.ID, basetypes.ToNodeFromID(route.ID), basetypes.EdgeProvides, route.FilePath, route.StartLine)
			provides.Origin = basetypes.OriginASTInferred
			result.AddEdge(provides)
		}
	}
}

// sameFileRouteHandlers filters handler candidates to the route's source file.
func sameFileRouteHandlers(candidates []*basetypes.Node, filePath string) []*basetypes.Node {
	var handlers []*basetypes.Node
	for _, candidate := range candidates {
		if candidate != nil && candidate.FilePath == filePath {
			handlers = append(handlers, candidate)
		}
	}
	return handlers
}

// routeProvidesAllowed prevents low-confidence route candidates from creating definite Provides edges.
func routeProvidesAllowed(route *basetypes.Node) bool {
	meta := route.Meta
	if route.Kind == basetypes.KindContract {
		contractMeta, _ := route.Meta[basetypes.MetaContractMeta].(map[string]any)
		meta = contractMeta
	}
	state, _ := meta[basetypes.MetaRouterResolutionState].(string)
	return state != basetypes.RouterResolutionCandidate && state != basetypes.RouterResolutionDynamic
}

func hasRouteEdge(edges []*basetypes.Edge, from, to string, kind basetypes.EdgeKind) bool {
	for _, edge := range edges {
		if edge != nil && edge.From == from && edge.To == to && edge.Kind == kind {
			return true
		}
	}
	return false
}

func routeHandlerNames(meta map[string]any) []string {
	if meta == nil {
		return nil
	}
	if handlers, ok := meta[basetypes.MetaRouteHandlers].([]string); ok {
		return handlers
	}
	return nil
}

// indexNodes 建立节点 ID 到节点的索引。
func indexNodes(nodes []*basetypes.Node) map[string]*basetypes.Node {
	indexed := make(map[string]*basetypes.Node, len(nodes))
	for _, node := range nodes {
		if node != nil && node.ID != "" {
			indexed[node.ID] = node
		}
	}
	return indexed
}

// isRouteNode 判断节点是否表示路由合同或兼容的路由事件。
func isRouteNode(node *basetypes.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == basetypes.KindEvent {
		return node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute
	}
	if node.Kind != basetypes.KindContract {
		return false
	}
	contractType := metaString(node.Meta, basetypes.MetaContractType)
	if contractType == "" {
		contractType = metaString(node.Meta, basetypes.MetaType)
	}
	if !isDispatchableContractType(contractType) {
		return false
	}
	role := metaString(node.Meta, basetypes.MetaRole)
	return role == "" || role == basetypes.ContractRoleProvider
}

// isDispatchableContractType 判断合同类型是否支持路由派生关系。
func isDispatchableContractType(contractType string) bool {
	switch contractType {
	case basetypes.ContractHTTP, basetypes.ContractGRPC, basetypes.ContractGraphQL, basetypes.ContractWS, basetypes.ContractThrift:
		return true
	default:
		return false
	}
}

// isRouteHandlerNode 判断节点是否可作为路由处理函数目标。
func isRouteHandlerNode(node *basetypes.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindClosure, basetypes.KindType, basetypes.KindGRPC:
		return true
	default:
		return false
	}
}

// metaString reads a string metadata value without widening the parser contract.
func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, _ := meta[key].(string)
	return value
}
