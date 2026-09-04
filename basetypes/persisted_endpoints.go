package basetypes

// MaterializePersistedEndpoints creates only the synthetic endpoints that the
// persistence contract explicitly allows. Parser normalization itself keeps
// resolved targets as extracted facts and never invents graph nodes.
func (r *ExtractionResult) MaterializePersistedEndpoints() {
	if r == nil {
		return
	}
	for _, edge := range r.Edges {
		if shouldMaterializePersistedEndpoint(edge) {
			r.ensureResolvedTargetNode(edge)
		}
	}
}

func shouldMaterializePersistedEndpoint(edge *Edge) bool {
	if edge == nil || !IsResolvedTarget(edge.To) {
		return false
	}
	switch edge.Kind {
	case EdgeImports, EdgeEmits:
		return true
	case EdgeCalls:
		target := ToNodeFromID(edge.To)
		return isPersistedSyntheticStdlibTarget(target) || isPersistedGoExternalTarget(target)
	default:
		return false
	}
}

// isPersistedSyntheticStdlibTarget reports whether a parser-owned standard-library target is approved for persistence.
func isPersistedSyntheticStdlibTarget(target ToNode) bool {
	return target.FilePath == "" && target.PkgName == "" && target.SystemLayer == SystemLayerStdlib && target.Language == LanguageRust
}

// isPersistedGoExternalTarget reports whether a Go external target is approved for persistence.
func isPersistedGoExternalTarget(target ToNode) bool {
	return target.Language == LanguageGo && target.FilePath == "" && target.PkgName != ""
}

// ensureResolvedTargetNode converts one explicitly approved resolved target
// into the canonical Node projection used by scoped graph persistence.
func (r *ExtractionResult) ensureResolvedTargetNode(edge *Edge) {
	if r == nil || edge == nil || !IsResolvedTarget(edge.To) {
		return
	}
	target := ToNodeFromID(edge.To)
	if target.NodeKind == "" {
		return
	}
	node, err := CanonicalNodeFromToNode(target)
	if err != nil {
		return
	}
	if edge.Meta != nil {
		if value, ok := edge.Meta[MetaRepoPrefix].(string); ok && value != "" {
			node.RepoPrefix = value
		}
		if value, ok := edge.Meta[MetaWorkspaceID].(string); ok && value != "" {
			node.WorkspaceID = value
		}
		if value, ok := edge.Meta[MetaProjectID].(string); ok && value != "" {
			node.ProjectID = value
		}
	}
	node.InitNodeID()
	for _, existing := range r.Nodes {
		if existing != nil && existing.ID == node.ID {
			edge.To = node.ID
			return
		}
	}
	edge.To = node.ID
	r.AddNode(node)
}
