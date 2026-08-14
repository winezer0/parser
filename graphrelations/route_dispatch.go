package graphrelations

import "github.com/winezer0/parser/basetypes"

// DeriveRouteDispatches 从 Provides 边统一派生路由到处理函数的 RouteDispatches 边。
func DeriveRouteDispatches(result *basetypes.ExtractionResult) {
	if result == nil || len(result.Nodes) == 0 {
		return
	}
	nodes := indexNodes(result.Nodes)
	deriveRouteHandlerProvides(result, nodes)
	for _, edge := range result.Edges {
		if !isRouteProviderEdge(edge, nodes) {
			continue
		}
		result.AddEdge(routeDispatchEdge(edge))
	}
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
		for _, handlerName := range routeHandlerNames(route.Meta) {
			for _, handler := range byName[handlerName] {
				if handler.FilePath != route.FilePath {
					continue
				}
				if hasRouteEdge(result.Edges, handler.ID, route.ID, basetypes.EdgeProvides) {
					continue
				}
				provides := basetypes.MakeEdge(handler.ID, basetypes.ToNodeFromID(route.ID), basetypes.EdgeProvides, route.FilePath, route.StartLine)
				provides.Origin = basetypes.OriginASTInferred
				result.AddEdge(provides)
			}
		}
	}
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
	if handler, ok := meta[basetypes.MetaHandler].(string); ok && handler != "" {
		return []string{handler}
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

// isRouteProviderEdge 判断 Provides 边是否连接到可派生的路由合同。
func isRouteProviderEdge(edge *basetypes.Edge, nodes map[string]*basetypes.Node) bool {
	if edge == nil || edge.Kind != basetypes.EdgeProvides || edge.From == "" || edge.To == "" {
		return false
	}
	route, ok := nodes[edge.To]
	if !ok || !isRouteNode(route) {
		return false
	}
	handler, ok := nodes[edge.From]
	if !ok {
		return true
	}
	return isRouteHandlerNode(handler)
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

// routeDispatchEdge 创建 Provides 的反向派生边。
func routeDispatchEdge(edge *basetypes.Edge) *basetypes.Edge {
	derived := *edge
	derived.From, derived.To = edge.To, edge.From
	derived.Kind = basetypes.EdgeRouteDispatches
	derived.Via = basetypes.ViaRouteProjection
	derived.ConfidenceLabel = basetypes.ConfidenceLabelFor(basetypes.EdgeRouteDispatches, derived.Confidence)
	derived.Origin = basetypes.OriginTierByEdge(basetypes.EdgeRouteDispatches, derived.Confidence, derived.Origin)
	derived.Meta = cloneRouteProjectionMeta(edge.Meta)
	return &derived
}

// cloneRouteProjectionMeta copies source metadata and records its derivation.
func cloneRouteProjectionMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta)+1)
	for key, value := range meta {
		cloned[key] = value
	}
	cloned[basetypes.MetaDerivedFrom] = string(basetypes.EdgeProvides)
	return cloned
}

// metaString reads a string metadata value without widening the parser contract.
func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, _ := meta[key].(string)
	return value
}
