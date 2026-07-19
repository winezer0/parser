package basetypes

// ApplyParserContextToNode 将 parser 上下文补充到节点字段与元数据。
//
// 入参说明：
//   - n 是待补充的节点，可为 nil。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：无；函数只填充空字段与缺失元数据，不重算既有 ID。
func ApplyParserContextToNode(n *Node, pc *ParserContext) {
	if n == nil || pc == nil {
		return
	}
	if pc.Workspace != nil {
		applyWorkspaceToNode(n, pc.Workspace)
	}
	applyParserContextMeta(&n.Meta, pc)
}

// ApplyParserContextToToNode 将 parser 上下文补充到 ToNode 结构字段。
//
// 入参说明：
//   - t 是待补充的边目标结构，可为 nil。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：无；函数只填充空字段，不修改已存在的目标 ID。
func ApplyParserContextToToNode(t *ToNode, pc *ParserContext) {
	if t == nil || pc == nil || pc.Workspace == nil {
		return
	}
	if t.RepoPrefix == "" {
		t.RepoPrefix = pc.Workspace.RepoPrefix
	}
	if t.WorkspaceID == "" {
		t.WorkspaceID = pc.Workspace.WorkspaceID
	}
	if t.ProjectID == "" {
		t.ProjectID = pc.Workspace.ProjectID
	}
}

// ApplyParserContextToEdge 将 parser 上下文补充到边元数据与未解析目标。
//
// 入参说明：
//   - e 是待补充的边，可为 nil。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：无；函数只重写可安全反序列化的 unresolved To，不修改 From 与 resolved To。
func ApplyParserContextToEdge(e *Edge, pc *ParserContext) {
	if e == nil || pc == nil {
		return
	}
	applyParserContextToEdgeTo(e, pc)
	applyParserContextMeta(&e.Meta, pc)
}

func applyParserContextToEdgeTo(e *Edge, pc *ParserContext) {
	if e.To == "" || !IsCanonicalUnresolvedTarget(e.To) {
		return
	}
	toNode := ParseToNode(e.To)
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
}

func applyParserContextMeta(meta *map[string]any, pc *ParserContext) {
	if pc.Workspace != nil {
		setContextMeta(meta, MetaRepoPrefix, pc.Workspace.RepoPrefix)
		setContextMeta(meta, MetaWorkspaceID, pc.Workspace.WorkspaceID)
		setContextMeta(meta, MetaProjectID, pc.Workspace.ProjectID)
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
