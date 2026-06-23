package basetypes

// Brief 方法返回精简版节点数据，仅保留列表展示所需字段。
func (n *Node) Brief() map[string]any {
	b := map[string]any{
		"id":         n.ID,
		"name":       n.Name,
		"kind":       n.Kind,
		"file_path":  n.FilePath,
		"start_line": n.StartLine,
	}
	if n.RepoPrefix != "" {
		b["repo_prefix"] = n.RepoPrefix
	}
	if n.WorkspaceID != "" {
		b["workspace_id"] = n.WorkspaceID
	}
	if n.ProjectID != "" {
		b["project_id"] = n.ProjectID
	}

	// 存在可见性标识visibility和简短文档摘要时一并返回。
	// 该精简数据用于代码符号检索、引用查询等列表展示场景，
	// 借助这两个字段可快速区分结果，无需额外调用接口获取源码详情。
	if v, ok := n.Meta[MetaVisibility].(string); ok && v != "" {
		b[MetaVisibility] = v
	}
	if r, ok := n.Meta[MetaReceiver].(string); ok && r != "" {
		b[MetaReceiver] = r
	}
	if rt, ok := n.Meta[MetaReturnType].(string); ok && rt != "" {
		b[MetaReturnType] = rt
	}
	if d, ok := n.Meta[MetaDoc].(string); ok && d != "" {
		// 文档内容截断至80个字符，完整内容仍保留在原节点中，此处仅作列表预览。
		const briefDocCap = 80
		if len(d) > briefDocCap {
			d = d[:briefDocCap] + "…"
		}
		b[MetaDoc] = d
	}
	// 测试相关分类标识，由索引器的测试关联解析流程生成。
	// 列表中展示该标识，可直接区分正式代码调用与测试代码调用，省去二次查询。
	if v, ok := n.Meta[MetaIsTest].(bool); ok && v {
		b[MetaIsTest] = true
	}
	if r, ok := n.Meta[MetaTestRole].(string); ok && r != "" {
		b[MetaTestRole] = r
	}
	if r, ok := n.Meta[MetaTestRunner].(string); ok && r != "" {
		b[MetaTestRunner] = r
	}
	if v, ok := n.Meta[MetaIsTestFile].(bool); ok && v {
		b[MetaIsTestFile] = true
	}

	// 文档章节类型节点没有函数签名，因此展示部分正文片段，
	// 让文档检索结果自带描述信息，无需额外读取完整内容。
	if n.Kind == KindDoc {
		if txt, ok := n.Meta[MetaSectionText].(string); ok && txt != "" {
			const snippetCap = 160
			if len(txt) > snippetCap {
				txt = txt[:snippetCap] + "\u2026"
			}
			b["section"] = txt
		}
	}

	// enclosing、enclosing_id 用于标识当前节点所属的上级代码对象，
	// 例如方法所属的接收者类型、字段所属的结构体、枚举成员所属的枚举、闭包所在的函数。
	// 该数据由节点ID规则解析得出，顶层代码符号无此信息。
	// 依托该字段，检索结果可直接展示完整归属关系，无需再次请求查询。
	if eid, ename := EnclosingFromID(n.ID, n.Kind); ename != "" {
		b["enclosing"] = ename
		b["enclosing_id"] = eid
	}

	// 绝对文件路径仅由 MCP 层在组装响应数据时填充，标准原始图谱节点该字段为空。
	if n.AbsoluteFilePath != "" {
		b["absolute_file_path"] = n.AbsoluteFilePath
	}
	return b
}

// IsProxyNode 判断当前节点是否为跨服务代理边节点
// 该判断依据节点结构体字段实现，而非节点ID格式；
// 与 IsStub（判断标准库/内置/外部模块存根节点）逻辑相互独立。
// 代理节点归属 remote:<slug>~ 来源命名空间，存根节点识别逻辑无法识别此类节点。
// 代理节点不参与图统计、BM25检索、社区聚类、各类分析器运算，也不会持久化到持久化存储。
func (n *Node) IsProxyNode() bool {
	return n != nil && n.Stub && n.Origin != ""
}
