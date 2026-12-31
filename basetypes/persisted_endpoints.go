package basetypes

// MaterializePersistedEndpoints creates only the synthetic endpoints that the
// persistence contract explicitly allows. Parser normalization itself keeps
// resolved targets as extracted facts and never invents graph nodes.
func (r *ExtractionResult) MaterializePersistedEndpoints() error {
	if r == nil {
		return nil
	}
	// The indexer has assigned node IDs since the parser last built its lookup.
	r.nodeIndex = nil
	for _, edge := range r.Edges {
		if edge == nil || edge.Kind != EdgeEmits && edge.Kind != EdgeCalls && edge.SyntheticTarget == nil {
			continue
		}
		if edge.SyntheticTarget != nil {
			if err := edge.ValidateSyntheticTarget(); err != nil {
				return err
			}
		}
		target := edge.TargetIdentity()
		if shouldMaterializeTarget(edge.Kind, target) {
			if err := r.ensureResolvedTargetNode(edge, target); err != nil {
				return err
			}
		}
	}
	return r.nodeIdentityErr
}

// shouldMaterializeTarget keeps the existing event and Rust standard-library admission rules.
func shouldMaterializeTarget(kind EdgeKind, target ToNode) bool {
	if !target.IsResolved || target.NodeKind == "" {
		return false
	}
	switch kind {
	case EdgeEmits:
		return true
	case EdgeCalls:
		return isPersistedSyntheticStdlibTarget(target)
	default:
		return false
	}
}

// isPersistedSyntheticStdlibTarget reports whether a parser-owned standard-library target is approved for persistence.
func isPersistedSyntheticStdlibTarget(target ToNode) bool {
	return target.FilePath == "" && target.PkgName == "" && target.SystemLayer == SystemLayerStdlib && target.Language == LanguageRust
}

// ensureResolvedTargetNode converts one explicitly approved resolved target
// into the canonical Node projection used by scoped graph persistence.
func (r *ExtractionResult) ensureResolvedTargetNode(edge *Edge, target ToNode) error {
	node, err := CanonicalNodeFromToNode(target)
	if err != nil {
		return err
	}
	if edge.Meta != nil && (edge.SyntheticTarget == nil || edge.Meta[MetaScopeID] == target.ScopeID) {
		if value, ok := edge.Meta[MetaRepoPrefix].(string); ok && value != "" && (edge.SyntheticTarget == nil || node.RepoPrefix == "") {
			node.RepoPrefix = value
		}
		if value, ok := edge.Meta[MetaWorkspaceID].(string); ok && value != "" && (edge.SyntheticTarget == nil || node.WorkspaceID == "") {
			node.WorkspaceID = value
		}
		if value, ok := edge.Meta[MetaProjectID].(string); ok && value != "" && (edge.SyntheticTarget == nil || node.ProjectID == "") {
			node.ProjectID = value
		}
	}
	node.InitNodeID()
	if existing := r.NodeByID(node.ID); existing != nil {
		if edge.SyntheticTarget != nil && !existing.IdentityTarget().SameNodeIdentity(node.IdentityTarget()) {
			return r.recordNodeIdentityConflict(node.ID, existing, node)
		}
	} else if r.AddNode(node) == "" && r.nodeIdentityErr != nil {
		return r.nodeIdentityErr
	}
	edge.SetTargetID(node.ID)
	edge.SyntheticTarget = nil
	return nil
}
