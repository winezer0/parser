package basetypes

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

// rebuildIndexes refreshes indexes after internal Nodes or Edges slice changes.
func (r *ExtractionResult) rebuildIndexes() {
	if r == nil {
		return
	}
	r.nodeIndex = nil
	r.edgeIndex = nil
	r.ensureNodeIndex()
	r.ensureEdgeIndex()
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
		return ToNode{}
	}
	return ToNodeFromID(id)
}

// EdgeTargetIdentity uses the facts on a virtual target or the extracted node at a resolved endpoint.
func (r *ExtractionResult) EdgeTargetIdentity(edge *Edge) ToNode {
	if edge == nil {
		return ToNode{}
	}
	if target, unresolved := edge.UnresolvedTargetInfo(); unresolved {
		return target
	}
	return r.EndpointIdentity(edge.To)
}
