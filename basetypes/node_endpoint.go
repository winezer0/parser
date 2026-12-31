package basetypes

import (
	"errors"
	"fmt"
	"reflect"
)

// ErrNodeIdentityCollision identifies equal IDs assigned to distinct node identities.
var ErrNodeIdentityCollision = errors.New("parser: node identity collision")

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
		edge.SetSourceID(result.canonicalKnownEndpoint(edge.From, edge.UnresolvedSource))
		edge.SetTargetID(result.canonicalKnownEndpoint(edge.To, edge.UnresolvedTarget))
	}
	result.edgeIndex = nil
}

// CanonicalizeNodeIDs rebuilds all persisted-node IDs after final enrichment
// and rewrites result references that still point to the pre-enrichment IDs.
func CanonicalizeNodeIDs(result *ExtractionResult) error {
	return canonicalizeNodeIDs(result, encodePreparedNodeIdentity)
}

// canonicalizeNodeIDs checks each derived identity before rewriting endpoints or dropping duplicates.
func canonicalizeNodeIDs(result *ExtractionResult, encode func(ToNode) string) error {
	if result == nil {
		return nil
	}
	if result.nodeIdentityErr != nil {
		return result.nodeIdentityErr
	}
	assignDistinctRouteQualNames(result.Nodes)
	ids := make([]string, len(result.Nodes))
	byID := make(map[string]*Node, len(result.Nodes))
	for index, node := range result.Nodes {
		if node == nil {
			continue
		}
		identity := node.IdentityTarget()
		id := encode(identity)
		ids[index] = id
		if first := byID[id]; first != nil {
			if !first.IdentityTarget().SameNodeIdentity(identity) {
				return result.recordNodeIdentityConflict(id, first, node)
			}
			continue
		}
		byID[id] = node
	}
	rewriteCanonicalNodeIDs(result, ids, byID)
	return nil
}

// rewriteCanonicalNodeIDs installs verified IDs and remaps every dependent record.
func rewriteCanonicalNodeIDs(result *ExtractionResult, ids []string, first map[string]*Node) {
	idMap := make(map[string]string, len(result.Nodes))
	nodes := result.Nodes[:0]
	for index, node := range result.Nodes {
		if node == nil {
			nodes = append(nodes, node)
			continue
		}
		oldID := node.ID
		node.ID = ids[index]
		if oldID != "" {
			idMap[oldID] = node.ID
		}
		if _, exists := first[node.ID]; !exists {
			continue
		}
		delete(first, node.ID)
		nodes = append(nodes, node)
	}
	result.Nodes = nodes
	result.nodeIndex = nil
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
			edge.SetSourceID(id)
		}
		if id, ok := idMap[edge.To]; ok {
			edge.SetTargetID(id)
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
	result.ensureNodeIndex()
	result.ensureEdgeIndex()
}

// recordNodeIdentityConflict prevents further finalization of an invalid extraction.
func (result *ExtractionResult) recordNodeIdentityConflict(id string, first, next *Node) error {
	if result.nodeIdentityErr == nil {
		result.nodeIdentityErr = fmt.Errorf("%w: %q identifies %s %q at %s:%d:%d and %s %q at %s:%d:%d",
			ErrNodeIdentityCollision, id,
			first.Kind, first.Name, first.FilePath, first.StartLine, first.StartCol,
			next.Kind, next.Name, next.FilePath, next.StartLine, next.StartCol)
	}
	return result.nodeIdentityErr
}

// ValidateCanonicalNodeIDs verifies the final parser node boundary. Every
// persisted parser node must be resolved and its ID must be reproducible from
// the node fields; unresolved targets belong only in Edge.To.
func ValidateCanonicalNodeIDs(result *ExtractionResult) error {
	if result == nil {
		return nil
	}
	if result.nodeIdentityErr != nil {
		return result.nodeIdentityErr
	}
	for index, node := range result.Nodes {
		if node == nil {
			continue
		}
		_, nativeErr := ParseNativeID(node.ID)
		if nativeErr != nil && !IsResolvedTarget(node.ID) {
			return fmt.Errorf("node %d has non-canonical persisted ID %q", index, node.ID)
		}
		if expected := encodePreparedNodeIdentity(node.IdentityTarget()); expected != node.ID {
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

// canonicalKnownEndpoint uses verified compact facts or existing legacy identity fields.
func (result *ExtractionResult) canonicalKnownEndpoint(id string, virtual *ToNode) string {
	node := result.NodeByID(id)
	if node != nil && node.ID == id && virtual == nil {
		if _, err := ParseNativeID(id); err == nil {
			return id
		}
	}
	parsed, native := endpointIdentityForBinding(id, virtual)
	if parsed.ID == "" {
		return id
	}
	if !parsed.IsResolved && parsed.FilePath == "" && parsed.StartLine <= 0 && parsed.StartCol <= 0 {
		return id
	}
	preferExactID := parsed.IsResolved || parsed.NodeKind == KindEvent && parsed.QualName != ""
	if preferExactID && node != nil && node.ID == id {
		return id
	}
	var match *Node
	var zeroColumnMatch *Node
	zeroColumnCount := 0
	var relaxed *Node
	relaxedCount := 0
	ambiguous := false
	for _, node := range result.Nodes {
		if preferExactID && node != nil && node.ID == id {
			return id
		}
		if !nodeMatchesToNode(node, parsed) {
			if nodeMatchesToNodeIgnoringColumn(node, parsed) {
				relaxed = node
				relaxedCount++
			}
			continue
		}
		if match != nil {
			if match.ID != node.ID {
				ambiguous = true
			}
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
	if native && ambiguous {
		return id
	}
	if match == nil {
		if relaxedCount == 1 {
			return relaxed.ID
		}
		return id
	}
	return match.ID
}

// endpointIdentityForBinding checks native virtual identities before looking for a local declaration.
func endpointIdentityForBinding(id string, virtual *ToNode) (ToNode, bool) {
	if _, err := ParseNativeID(id); err == nil {
		if virtual == nil || virtual.IsResolved || virtual.ID != id || virtual.NativeNodeID() != id {
			return ToNode{}, true
		}
		return *virtual, true
	}
	return ToNodeFromID(id), false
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
