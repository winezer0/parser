package basetypes

// ApplyCurrentModuleOwnership fills ownership only for a producer-proven definition.
// The caller establishes ownership; source provenance alone is not sufficient.
func ApplyCurrentModuleOwnership(n *Node, pc *ParserContext) {
	if n == nil || n.ModuleClass != ModuleUnknown || pc == nil || pc.Module == nil {
		return
	}
	n.ModuleClass = pc.Module.ModuleClass
}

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
	values := parserContextValuesFrom(pc)
	applyContextToNodeFields(n, values)
	applyContextToNodeMeta(&n.Meta, values)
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
	applyContextToTargetFields(t, parserContextValuesFrom(pc))
}

// ApplyParserContextToEdge fills edge metadata from parser context.
//
// Parameter notes:
//   - e is the edge to enrich and may be nil.
//   - pc is the read-only parser context and may be nil.
//
// Return notes: this function never modifies edge endpoints or argument metadata.
func ApplyParserContextToEdge(e *Edge, pc *ParserContext) {
	if e == nil || pc == nil {
		return
	}
	applyContextToEdgeMeta(&e.Meta, parserContextValuesFrom(pc))
}

type parserContextValues struct {
	repoPrefix, workspaceID, projectID, scopeID           string
	workspaceRoot, moduleName, moduleRoot, moduleLanguage string
	rustCrateName, rustTargetID, rustTargetState          string
	systemEnvironment                                     SystemEnvironment
}

func parserContextValuesFrom(pc *ParserContext) parserContextValues {
	values := parserContextValues{}
	if pc == nil {
		return values
	}
	if pc.Workspace != nil {
		values.repoPrefix = pc.Workspace.RepoPrefix
		values.workspaceID = pc.Workspace.WorkspaceID
		values.projectID = pc.Workspace.ProjectID
		values.scopeID = pc.Workspace.ScopeID
		values.workspaceRoot = pc.Workspace.Root
	}
	if pc.Module != nil {
		values.moduleName = pc.Module.ModuleName
		values.moduleRoot = pc.Module.Root
		values.moduleLanguage = pc.Module.Language
		values.systemEnvironment = pc.Module.SystemEnvironment
		values.rustCrateName = pc.Module.RustCrateName
		values.rustTargetID = pc.Module.RustCrateTargetID
		values.rustTargetState = string(pc.Module.RustCrateTargetState)
	}
	return values
}

func applyContextToNodeFields(n *Node, values parserContextValues) {
	if n.RepoPrefix == "" {
		n.RepoPrefix = values.repoPrefix
	}
	if n.WorkspaceID == "" {
		n.WorkspaceID = values.workspaceID
	}
	if n.ProjectID == "" {
		n.ProjectID = values.projectID
	}
	if n.ScopeID == "" {
		n.ScopeID = values.scopeID
	}
	if n.Language == "" {
		n.Language = values.moduleLanguage
	}
}

func applyContextToTargetFields(t *ToNode, values parserContextValues) {
	if t.RepoPrefix == "" {
		t.RepoPrefix = values.repoPrefix
	}
	if t.WorkspaceID == "" {
		t.WorkspaceID = values.workspaceID
	}
	if t.ProjectID == "" {
		t.ProjectID = values.projectID
	}
	if t.ScopeID == "" {
		t.ScopeID = values.scopeID
	}
	if t.Language == "" {
		t.Language = values.moduleLanguage
	}
}

func applyContextToNodeMeta(meta *map[string]any, values parserContextValues) {
	setContextMeta(meta, MetaWorkspaceRoot, values.workspaceRoot)
	setContextMeta(meta, MetaModuleName, values.moduleName)
	setContextMeta(meta, MetaModuleRoot, values.moduleRoot)
	setContextMeta(meta, MetaModuleLanguage, values.moduleLanguage)
	setContextMeta(meta, MetaSystemVersion, values.systemEnvironment.Version)
	setContextMeta(meta, MetaSystemPlatform, values.systemEnvironment.Platform)
	setContextMeta(meta, MetaRustCrateName, values.rustCrateName)
	setContextMeta(meta, MetaRustTargetID, values.rustTargetID)
	setContextMeta(meta, MetaRustTargetState, values.rustTargetState)
}

func applyContextToEdgeMeta(meta *map[string]any, values parserContextValues) {
	for _, entry := range []struct{ key, value string }{
		{MetaRepoPrefix, values.repoPrefix}, {MetaWorkspaceID, values.workspaceID},
		{MetaProjectID, values.projectID}, {MetaScopeID, values.scopeID},
		{MetaWorkspaceRoot, values.workspaceRoot}, {MetaModuleName, values.moduleName},
		{MetaModuleRoot, values.moduleRoot}, {MetaModuleLanguage, values.moduleLanguage},
		{MetaSystemVersion, values.systemEnvironment.Version}, {MetaSystemPlatform, values.systemEnvironment.Platform},
	} {
		setContextMeta(meta, entry.key, entry.value)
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
