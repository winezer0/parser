package graphrelations

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgededup"
	"github.com/winezer0/parser/tsemitter"
)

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
	edgededup.Normalize(result)
}

func deriveRouteHandlerProvides(result *basetypes.ExtractionResult, nodes map[string]*basetypes.Node) {
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "", FileID: "", Language: "", Result: result})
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
			if existing := findRouteEdge(result.Edges, handler.ID, route.ID, basetypes.EdgeProvides); existing != nil {
				ensureRouteFrameworkBinding(existing, route, handler)
				continue
			}
			provides := em.Edge(tsemitter.EdgeSpec{From: handler.ID, To: basetypes.ToNodeFromID(route.ID), Kind: basetypes.EdgeProvides, Line: route.StartLine, SourceFile: route.FilePath})
			provides.Origin = basetypes.OriginASTInferred
			ensureRouteFrameworkBinding(provides, route, handler)
			result.AddEdge(provides)
		}
	}
}

// ensureRouteFrameworkBinding fills only edges that do not already carry parser-owned binding evidence.
func ensureRouteFrameworkBinding(edge *basetypes.Edge, route, handler *basetypes.Node) {
	if edge == nil {
		return
	}
	if _, exists := basetypes.FrameworkBindingFromMeta(edge.Meta); exists {
		return
	}
	edge.Meta = basetypes.ApplyFrameworkBinding(edge.Meta, routeFrameworkBinding(route, handler))
}

// routeFrameworkBinding builds the authoritative runtime identity for a resolved route provider.
func routeFrameworkBinding(route, handler *basetypes.Node) basetypes.FrameworkBinding {
	dispatchID := metaString(route.Meta, basetypes.MetaContractID)
	if dispatchID == "" {
		dispatchID = route.ID
	}
	return basetypes.NewAuthoritativeRouteBinding(route.FilePath, route.StartLine, dispatchID, route.ID, handler.ID)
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
	return findRouteEdge(edges, from, to, kind) != nil
}

// findRouteEdge returns the existing logical route relation when present.
func findRouteEdge(edges []*basetypes.Edge, from, to string, kind basetypes.EdgeKind) *basetypes.Edge {
	for _, edge := range edges {
		if edge != nil && edge.From == from && edge.To == to && edge.Kind == kind {
			return edge
		}
	}
	return nil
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

// indexNodes builds an index from node IDs to nodes.
func indexNodes(nodes []*basetypes.Node) map[string]*basetypes.Node {
	indexed := make(map[string]*basetypes.Node, len(nodes))
	for _, node := range nodes {
		if node != nil && node.ID != "" {
			indexed[node.ID] = node
		}
	}
	return indexed
}

// isRouteNode reports whether a node represents a route contract or compatible route event.
func isRouteNode(node *basetypes.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == basetypes.KindEvent {
		return node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute &&
			node.Meta[basetypes.MetaRole] != basetypes.ContractRoleConsumer
	}
	if node.Kind != basetypes.KindContract {
		return false
	}
	contractType := metaString(node.Meta, basetypes.MetaContractType)
	if !isDispatchableContractType(contractType) {
		return false
	}
	role := metaString(node.Meta, basetypes.MetaRole)
	return role == "" || role == basetypes.ContractRoleProvider
}

// isDispatchableContractType reports whether a contract type supports derived route relations.
func isDispatchableContractType(contractType string) bool {
	switch contractType {
	case basetypes.ContractHTTP, basetypes.ContractGRPC, basetypes.ContractGraphQL, basetypes.ContractWS, basetypes.ContractThrift:
		return true
	default:
		return false
	}
}

// isRouteHandlerNode reports whether a node can be a route handler target.
func isRouteHandlerNode(node *basetypes.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindClosure, basetypes.KindType:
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
