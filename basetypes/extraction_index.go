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
