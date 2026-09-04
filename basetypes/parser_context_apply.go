package basetypes

// ApplyParserContextToNode fills node fields and metadata from parser context.
//
// Parameter notes:
//   - n is the node to enrich and may be nil.
//   - pc is the read-only parser context and may be nil.
//
// Return notes: this function only fills empty fields and missing metadata.
// It does not recompute an existing ID.
func ApplyParserContextToNode(n *Node, pc *ParserContext) {
	if n == nil || pc == nil {
		return
	}
	if pc.Workspace != nil {
		applyWorkspaceToNode(n, pc.Workspace)
	}
	if pc.Module != nil {
		if n.Language == "" {
			n.Language = pc.Module.Language
		}
	}
	applyParserContextNodeMeta(&n.Meta, pc)
}

// ApplyParserContextToToNode fills ToNode fields from parser context.
//
// Parameter notes:
//   - t is the target structure to enrich and may be nil.
//   - pc is the read-only parser context and may be nil.
//
// Return notes: this function only fills empty fields and does not modify an
// existing target ID.
func ApplyParserContextToToNode(t *ToNode, pc *ParserContext) {
	if t == nil || pc == nil {
		return
	}
	if pc.Workspace != nil {
		if t.RepoPrefix == "" {
			t.RepoPrefix = pc.Workspace.RepoPrefix
		}
		if t.WorkspaceID == "" {
			t.WorkspaceID = pc.Workspace.WorkspaceID
		}
		if t.ProjectID == "" {
			t.ProjectID = pc.Workspace.ProjectID
		}
		if t.ScopeID == "" {
			t.ScopeID = pc.Workspace.ScopeID
		}
	}
	if pc.Module != nil {
		if t.Language == "" {
			t.Language = pc.Module.Language
		}
	}
}

// ApplyParserContextToEdge fills edge metadata and unresolved targets from parser context.
//
// Parameter notes:
//   - e is the edge to enrich and may be nil.
//   - pc is the read-only parser context and may be nil.
//
// Return notes: this function only rewrites unresolved To values that can be
// safely reserialized. It does not modify From or resolved To values.
func ApplyParserContextToEdge(e *Edge, pc *ParserContext) {
	if e == nil {
		return
	}
	normalizeArgumentEdgeMeta(e)
	if pc == nil {
		return
	}
	applyParserContextToEdgeTo(e, pc)
	applyParserContextMeta(&e.Meta, pc)
}

// normalizeArgumentEdgeMeta keeps both historical argument-position keys in
// sync. Parsers may emit either key, while downstream consumers can use one
// canonical shape without breaking older language handlers.
func normalizeArgumentEdgeMeta(e *Edge) {
	if e.Kind != EdgeArgOf || e.Meta == nil {
		return
	}
	index, hasIndex := e.Meta[MetaArgIndex].(int)
	position, hasPosition := e.Meta[MetaArgPosition].(int)
	if hasIndex && !hasPosition {
		e.Meta[MetaArgPosition] = index
	}
	if hasPosition && !hasIndex {
		e.Meta[MetaArgIndex] = position
	}
}

func applyParserContextToEdgeTo(e *Edge, pc *ParserContext) {
	if e.To == "" || !IsCanonicalUnresolvedTarget(e.To) {
		return
	}
	toNode := ToNodeFromID(e.To)
	if toNode.ID == "" || toNode.IsResolved {
		return
	}
	ApplyParserContextToToNode(&toNode, pc)
	e.To = toNode.ToNodeID()
}

func applyWorkspaceToNode(n *Node, wc *WorkspaceContext) {
	if n.RepoPrefix == "" {
		n.RepoPrefix = wc.RepoPrefix
	}
	if n.WorkspaceID == "" {
		n.WorkspaceID = wc.WorkspaceID
	}
	if n.ProjectID == "" {
		n.ProjectID = wc.ProjectID
	}
	if n.ScopeID == "" {
		n.ScopeID = wc.ScopeID
	}
}

func applyParserContextMeta(meta *map[string]any, pc *ParserContext) {
	if pc.Workspace != nil {
		setContextMeta(meta, MetaRepoPrefix, pc.Workspace.RepoPrefix)
		setContextMeta(meta, MetaWorkspaceID, pc.Workspace.WorkspaceID)
		setContextMeta(meta, MetaProjectID, pc.Workspace.ProjectID)
		setContextMeta(meta, MetaScopeID, pc.Workspace.ScopeID)
		setContextMeta(meta, MetaWorkspaceRoot, pc.Workspace.Root)
	}
	if pc.Module != nil {
		setContextMeta(meta, MetaModuleName, pc.Module.ModuleName)
		setContextMeta(meta, MetaModuleRoot, pc.Module.Root)
		setContextMeta(meta, MetaModuleLanguage, pc.Module.Language)
	}
}

func applyParserContextNodeMeta(meta *map[string]any, pc *ParserContext) {
	if pc == nil {
		return
	}
	if pc.Workspace != nil {
		setContextMeta(meta, MetaWorkspaceRoot, pc.Workspace.Root)
	}
	if pc.Module != nil {
		setContextMeta(meta, MetaModuleName, pc.Module.ModuleName)
		setContextMeta(meta, MetaModuleRoot, pc.Module.Root)
		setContextMeta(meta, MetaModuleLanguage, pc.Module.Language)
	}
}

func setContextMeta(meta *map[string]any, key, value string) {
	if key == "" || value == "" {
		return
	}
	if *meta == nil {
		*meta = make(map[string]any)
	}
	if _, exists := (*meta)[key]; !exists {
		(*meta)[key] = value
	}
}
