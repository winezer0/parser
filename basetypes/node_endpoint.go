package basetypes

import (
	"fmt"
	"reflect"
)

// CanonicalizeKnownNodeEndpoints rewrites resolved edge endpoints to the
// canonical ID of a unique node in the same extraction result.
func CanonicalizeKnownNodeEndpoints(result *ExtractionResult) {
	if result == nil || len(result.Nodes) == 0 {
		return
	}
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		edge.From = canonicalKnownEndpoint(edge.From, result.Nodes)
		edge.To = canonicalKnownEndpoint(edge.To, result.Nodes)
	}
	result.edgeIndex = nil
}

// CanonicalizeNodeIDs rebuilds all persisted-node IDs after final enrichment
// and rewrites result references that still point to the pre-enrichment IDs.
func CanonicalizeNodeIDs(result *ExtractionResult) {
	if result == nil {
		return
	}
	idMap := make(map[string]string, len(result.Nodes))
	seen := make(map[string]bool, len(result.Nodes))
	assignDistinctRouteQualNames(result.Nodes)
	nodes := result.Nodes[:0]
	for _, node := range result.Nodes {
		if node == nil {
			nodes = append(nodes, node)
			continue
		}
		oldID := node.ID
		node.InitNodeID()
		if oldID != "" {
			idMap[oldID] = node.ID
		}
		if seen[node.ID] {
			continue
		}
		seen[node.ID] = true
		nodes = append(nodes, node)
	}
	result.Nodes = nodes
	rewrite := func(id string) string {
		if replacement, ok := idMap[id]; ok {
			return replacement
		}
		return id
	}
	for _, node := range result.Nodes {
		if node != nil {
			RewriteValueBindingReferences(node.Meta, rewrite)
		}
	}
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if id, ok := idMap[edge.From]; ok {
			edge.From = id
		}
		if id, ok := idMap[edge.To]; ok {
			edge.To = id
		}
		RewriteValueBindingReferences(edge.Meta, rewrite)
	}
	for _, value := range result.ConstValues {
		if value != nil {
			if id, ok := idMap[value.NodeID]; ok {
				value.NodeID = id
			}
		}
	}
	CanonicalizeKnownNodeEndpoints(result)
	result.rebuildIndexes()
}

// ValidateCanonicalNodeIDs verifies the final parser node boundary. Every
// persisted parser node must be resolved and its ID must be reproducible from
// the node fields; unresolved targets belong only in Edge.To.
func ValidateCanonicalNodeIDs(result *ExtractionResult) error {
	if result == nil {
		return nil
	}
	for index, node := range result.Nodes {
		if node == nil {
			continue
		}
		if !IsResolvedTarget(node.ID) {
			return fmt.Errorf("node %d has non-canonical persisted ID %q", index, node.ID)
		}
		if expected := node.identityToNode().InitToNodeID(); expected != node.ID {
			return fmt.Errorf("node %d ID %q does not match canonical identity %q", index, node.ID, expected)
		}
	}
	return nil
}

func assignDistinctRouteQualNames(nodes []*Node) {
	groups := make(map[string][]*Node)
	for _, node := range nodes {
		if node == nil {
			continue
		}
		groups[nodeIdentityWithoutQualName(node)] = append(groups[nodeIdentityWithoutQualName(node)], node)
	}
	for _, group := range groups {
		discriminators := make(map[string]bool)
		for _, node := range group {
			if node.Kind != KindEvent || node.Meta == nil || node.Meta[MetaEventKind] != EventKindRoute {
				continue
			}
			method, _ := node.Meta[MetaHTTPMethod].(string)
			if method == "" {
				method = "ANY"
			}
			framework, _ := node.Meta[MetaFramework].(string)
			discriminators[framework+":"+method] = true
		}
		if len(discriminators) < 2 {
			continue
		}
		for _, node := range group {
			if node.Kind != KindEvent || node.Meta == nil || node.Meta[MetaEventKind] != EventKindRoute {
				continue
			}
			method, _ := node.Meta[MetaHTTPMethod].(string)
			if method == "" {
				method = "ANY"
			}
			framework, _ := node.Meta[MetaFramework].(string)
			if method != "" {
				node.QualName = "route." + framework + "." + method + "." + node.Name
			}
		}
	}
}

func nodeIdentityWithoutQualName(node *Node) string {
	return ToNode{
		FilePath: node.FilePath, Name: node.Name, NodeKind: node.Kind,
		StartLine: node.StartLine, StartCol: node.StartCol, PkgName: node.PkgName,
		SystemLayer: node.SystemLayer,
		TypeName:    node.TypeName, Language: node.Language, Ecosys: node.Ecosys,
		Version: node.Version,
		ScopeID: node.ScopeID, ArgCount: node.ArgCount, IsResolved: true,
	}.InitToNodeID()
}

func canonicalKnownEndpoint(id string, nodes []*Node) string {
	parsed := ToNodeFromID(id)
	if parsed.ID == "" {
		return id
	}
	if !parsed.IsResolved && parsed.FilePath == "" && parsed.StartLine <= 0 && parsed.StartCol <= 0 {
		return id
	}
	if parsed.IsResolved || parsed.NodeKind == KindEvent && parsed.QualName != "" {
		for _, node := range nodes {
			if node != nil && node.ID == id {
				return id
			}
		}
	}
	var match *Node
	var zeroColumnMatch *Node
	zeroColumnCount := 0
	var relaxed *Node
	relaxedCount := 0
	for _, node := range nodes {
		if !nodeMatchesToNode(node, parsed) {
			if nodeMatchesToNodeIgnoringColumn(node, parsed) {
				relaxed = node
				relaxedCount++
			}
			continue
		}
		if match != nil {
			if node.StartCol == 0 {
				zeroColumnMatch = node
				zeroColumnCount++
			}
			continue
		}
		match = node
		if node.StartCol == 0 {
			zeroColumnMatch = node
			zeroColumnCount = 1
		}
	}
	if zeroColumnCount == 1 && parsed.StartCol <= 0 {
		return zeroColumnMatch.ID
	}
	if match == nil {
		if relaxedCount == 1 {
			return relaxed.ID
		}
		return id
	}
	return match.ID
}

func nodeMatchesToNodeIgnoringColumn(node *Node, parsed ToNode) bool {
	if !nodeEndpointContextMatches(node, parsed) {
		return false
	}
	if name := parsed.SymbolName(); name != "" && node.Name != name {
		return false
	}
	if parsed.NodeKind == KindEvent && parsed.QualName != "" && node.QualName != parsed.QualName {
		return false
	}
	return (parsed.FilePath == "" || parsed.FilePath == node.FilePath) &&
		(parsed.StartLine <= 0 || parsed.StartLine == node.StartLine) &&
		(parsed.TypeName == "" || parsed.TypeName == node.TypeName) &&
		(parsed.ScopeID == "" || parsed.ScopeID == node.ScopeID) &&
		(parsed.Version == "" || parsed.Version == node.Version) &&
		(parsed.ArgCount == nil || reflect.DeepEqual(parsed.ArgCount, node.ArgCount))
}

func nodeMatchesToNode(node *Node, parsed ToNode) bool {
	if !nodeEndpointContextMatches(node, parsed) {
		return false
	}
	if name := parsed.SymbolName(); name != "" && node.Name != name {
		return false
	}
	if parsed.NodeKind == KindEvent && parsed.QualName != "" && node.QualName != parsed.QualName {
		return false
	}
	if parsed.FilePath != "" && parsed.FilePath != node.FilePath {
		return false
	}
	if parsed.StartLine > 0 && parsed.StartLine != node.StartLine {
		return false
	}
	if parsed.StartCol > 0 && parsed.StartCol != node.StartCol {
		return false
	}
	if parsed.TypeName != "" && parsed.TypeName != node.TypeName {
		return false
	}
	if parsed.ScopeID != "" && parsed.ScopeID != node.ScopeID {
		return false
	}
	if parsed.Version != "" && parsed.Version != node.Version {
		return false
	}
	return parsed.ArgCount == nil || reflect.DeepEqual(parsed.ArgCount, node.ArgCount)
}

// nodeEndpointContextMatches preserves explicit language and package constraints during canonicalization.
func nodeEndpointContextMatches(node *Node, parsed ToNode) bool {
	return node != nil && parsed.NodeKind == node.Kind &&
		(parsed.Language == "" || parsed.Language == node.Language) &&
		(parsed.PkgName == "" || parsed.PkgName == node.PkgName)
}
