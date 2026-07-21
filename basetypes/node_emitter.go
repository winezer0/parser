package basetypes

import sitter "github.com/winezer0/parser/tsitter"

// NodeEmitter 节点/边发射辅助器，消除各语言提取器中重复的 Node 构造 + 边创建代码  //需要进一步实现调用
// 使用方式：各语言 Extract() 中创建 NodeEmitter 实例，传入所有 emitXxx 函数
type NodeEmitter struct {
	FilePath string // 当前文件路径
	FileID   string // 文件节点 ID
	Language string // 语言标识（"go"/"python"/"csharp"...）
	PkgName  string // 代码级包名（由语言提取器在 ExtractNodes 中设置）
	Result   *ExtractionResult
	Seen     map[string]bool // 文件级去重映射
	Root     *sitter.Node    // 当前文件 AST 根节点
	Context  *ParserContext  // parser 外部只读上下文
}

// NodeSpec 描述待构造节点的结构化输入。
type NodeSpec struct {
	Kind      NodeKind
	Name      string
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	TypeName  string
	Meta      map[string]any
	ArgCount  *int
}

// EdgeSpec 描述待构造边的结构化输入。
type EdgeSpec struct {
	From string
	To   ToNode
	Kind EdgeKind
	Line int
}

// NewNodeEmitter 创建发射器并自动添加文件节点到 result
func NewNodeEmitter(root *sitter.Node, filePath, fileID, language string, result *ExtractionResult) NodeEmitter {
	return NodeEmitter{
		Root:     root,
		FilePath: filePath,
		FileID:   fileID,
		Language: language,
		Result:   result,
		Seen:     make(map[string]bool),
	}
}

// Node 创建节点对象但不写入结果集。
// 参数 spec 描述节点基础信息；返回值为已补齐默认上下文和 ID 的节点。
func (e *NodeEmitter) Node(spec NodeSpec) *Node {
	toNode := ToNode{
		FilePath:   e.FilePath,
		Name:       spec.Name,
		NodeKind:   spec.Kind,
		StartLine:  spec.StartLine,
		StartCol:   spec.StartCol,
		PkgName:    e.PkgName,
		TypeName:   spec.TypeName,
		ArgCount:   spec.ArgCount,
		IsResolved: true,
	}
	id := ToNodeIDWithContext(toNode, e.Context)
	node := &Node{
		ID:        id,
		Kind:      spec.Kind,
		Name:      spec.Name,
		FilePath:  e.FilePath,
		StartLine: spec.StartLine,
		StartCol:  spec.StartCol,
		EndLine:   spec.EndLine,
		EndCol:    spec.EndCol,
		Language:  e.Language,
		Meta:      spec.Meta,
		ArgCount:  spec.ArgCount,
		PkgName:   e.PkgName,
		TypeName:  spec.TypeName,
	}
	ApplyParserContextToNode(node, e.Context)
	node.UpdateQualName(spec.Name, spec.Kind)
	return node
}

// Edge 创建任意类型边但不写入结果集。
// 参数 spec 描述边事实；返回已补齐上下文的边。
func (e *NodeEmitter) Edge(spec EdgeSpec) *Edge {
	ApplyParserContextToToNode(&spec.To, e.Context)
	edge := MakeEdge(spec.From, spec.To, spec.Kind, e.FilePath, spec.Line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// PrepareNode 补齐预构造节点的默认字段但不写入结果集。
// 参数 node 为待补齐节点；返回同一节点指针，nil 输入返回 nil。
func (e *NodeEmitter) PrepareNode(node *Node) *Node {
	if node == nil {
		return nil
	}
	if node.PkgName == "" {
		node.PkgName = e.PkgName
	}
	if node.Language == "" {
		node.Language = e.Language
	}
	if node.FilePath == "" {
		node.FilePath = e.FilePath
	}
	if node.ID == "" {
		toNode := ToNode{
			FilePath:   node.FilePath,
			Name:       node.Name,
			NodeKind:   node.Kind,
			StartLine:  node.StartLine,
			StartCol:   node.StartCol,
			PkgName:    node.PkgName,
			TypeName:   node.TypeName,
			ArgCount:   node.ArgCount,
			Language:   node.Language,
			IsResolved: true,
		}
		node.ID = ToNodeIDWithContext(toNode, e.Context)
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	promoteImportNodeSource(node)
	ApplyParserContextToNode(node, e.Context)
	node.UpdateQualName(node.Name, node.Kind)
	return node
}

// PrepareEdge 补齐预构造边的默认字段但不写入结果集。
// 参数 edge 为待补齐边；返回同一边指针，nil 输入返回 nil。
func (e *NodeEmitter) PrepareEdge(edge *Edge) *Edge {
	if edge == nil {
		return nil
	}
	if edge.SourceFile == "" {
		edge.SourceFile = e.FilePath
	}
	ApplyParserContextToEdge(edge, e.Context)
	clearImportEdgeSourceMeta(edge)
	return edge
}

// promoteImportNodeSource 将 import 临时元数据提升到 Node.Source。
func promoteImportNodeSource(node *Node) {
	if node == nil || node.Kind != KindImport || node.Meta == nil {
		return
	}
	if source, ok := node.Meta[MetaSource].(string); ok {
		node.Source = NormalizeImportSource(source)
	}
	delete(node.Meta, MetaSource)
	delete(node.Meta, MetaIsExternal)
}

// clearImportEdgeSourceMeta 清除 import 边的来源镜像元数据。
func clearImportEdgeSourceMeta(edge *Edge) {
	if edge == nil || edge.Kind != EdgeImports || edge.Meta == nil {
		return
	}
	delete(edge.Meta, MetaSource)
	delete(edge.Meta, MetaIsExternal)
}

// DupeKey 生成文件级去重键（filePath::name）
func (e *NodeEmitter) DupeKey(name string) string {
	return e.FilePath + "::" + name
}

// TryAdd 尝试加入去重表，已存在返回 false
// 使用方式：
//
//	if !em.TryAdd(em.DupeKey(name)) { return }
func (e *NodeEmitter) TryAdd(key string) bool {
	if e.Seen[key] {
		return false
	}
	e.Seen[key] = true
	return true
}

// TryAddID 用 string 去重
func (e *NodeEmitter) TryAddID(id string) bool {
	key := id
	if e.Seen[key] {
		return false
	}
	e.Seen[key] = true
	return true
}

// FindNodeID 在已有节点中查找匹配的节点 ID
func (e *NodeEmitter) FindNodeID(kind NodeKind, name string) string {
	for _, n := range e.Result.Nodes {
		if n.Kind == kind && n.Name == name && n.FilePath == e.FilePath {
			return n.ID
		}
	}
	return ""
}

// HasNode 判断节点是否已存在
func (e *NodeEmitter) HasNode(id string) bool {
	for _, n := range e.Result.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}
