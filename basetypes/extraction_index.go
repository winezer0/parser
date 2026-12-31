package basetypes

import "fmt"

// ensureNodeIndex lazily builds the node identity index used by AddNode and NodeByID.
func (r *ExtractionResult) ensureNodeIndex() {
	if r == nil || r.nodeIndex != nil {
		return
	}
	r.nodeIndex = make(map[string]*Node, len(r.Nodes))
	for _, node := range r.Nodes {
		if !isIndexedNode(node) {
			continue
		}
		if _, exists := r.nodeIndex[node.ID]; !exists {
			r.nodeIndex[node.ID] = node
		}
	}
}

// ensureEdgeIndex lazily builds the normalized edge identity index used by AddEdge.
func (r *ExtractionResult) ensureEdgeIndex() {
	if r == nil || r.edgeIndex != nil {
		return
	}
	r.edgeIndex = make(map[string]*Edge, len(r.Edges))
	for _, edge := range r.Edges {
		if edge == nil {
			continue
		}
		edge.NormalizeEdge()
		key := StableEdgeSignature(edge)
		if _, exists := r.edgeIndex[key]; !exists {
			r.edgeIndex[key] = edge
		}
	}
}

func isIndexedNode(node *Node) bool {
	return node != nil && node.ID != ""
}

// NodeByID returns the first extracted node with the canonical identity.
func (r *ExtractionResult) NodeByID(id string) *Node {
	if r == nil || id == "" {
		return nil
	}
	r.ensureNodeIndex()
	return r.nodeIndex[id]
}

// EndpointIdentity reads native identities from extracted nodes and decodes existing legacy IDs.
func (r *ExtractionResult) EndpointIdentity(id string) ToNode {
	if _, err := ParseNativeID(id); err == nil {
		if node := r.NodeByID(id); node != nil && node.ID == id {
			return node.IdentityTarget()
		}
		if r != nil && r.virtualEndpoints[id] != nil {
			return *r.virtualEndpoints[id]
		}
		return ToNode{}
	}
	return ToNodeFromID(id)
}

// RememberVirtualEndpoint retains the prepared facts behind a file-local compact identity.
func (r *ExtractionResult) RememberVirtualEndpoint(target ToNode) {
	if r == nil || target.IsResolved {
		return
	}
	if _, err := ParseNativeID(target.ID); err != nil {
		return
	}
	if node := r.NodeByID(target.ID); node != nil && node.ID == target.ID {
		r.recordEndpointIdentityConflict(target.ID)
		return
	}
	if previous := r.virtualEndpoints[target.ID]; previous != nil {
		if !previous.SameNodeIdentity(target) {
			r.recordEndpointIdentityConflict(target.ID)
		}
		return
	}
	if r.virtualEndpoints == nil {
		r.virtualEndpoints = make(map[string]*ToNode)
	}
	r.virtualEndpoints[target.ID] = target.Clone()
}

// recordEndpointIdentityConflict rejects any identity shared by different endpoint facts.
func (r *ExtractionResult) recordEndpointIdentityConflict(id string) {
	if r.nodeIdentityErr == nil {
		r.nodeIdentityErr = fmt.Errorf("%w: %q identifies distinct endpoints", ErrNodeIdentityCollision, id)
	}
}

// AttachUnresolvedSource carries file-local source facts across the extraction boundary.
func (r *ExtractionResult) AttachUnresolvedSource(edge *Edge) {
	if r != nil && edge != nil {
		edge.UnresolvedSource = r.virtualEndpoints[edge.From].Clone()
	}
}

// EdgeTargetIdentity uses the facts on a virtual target or the extracted node at a resolved endpoint.
func (r *ExtractionResult) EdgeTargetIdentity(edge *Edge) ToNode {
	if edge == nil {
		return ToNode{}
	}
	if edge.SyntheticTarget != nil {
		return edge.TargetIdentity()
	}
	if target, unresolved := edge.UnresolvedTargetInfo(); unresolved {
		return target
	}
	return r.EndpointIdentity(edge.To)
}

// EdgeSourceIdentity reads prepared virtual facts or the declared source node.
func (r *ExtractionResult) EdgeSourceIdentity(edge *Edge) ToNode {
	if edge == nil {
		return ToNode{}
	}
	if edge.UnresolvedSource != nil {
		source, _ := edge.UnresolvedSourceInfo()
		return source
	}
	return r.EndpointIdentity(edge.From)
}
