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

// NewNodeEmitter 创建发射器并自动添加文件节点到 result
func NewNodeEmitter(root *sitter.Node, filePath, fileID, language string, result *ExtractionResult) NodeEmitter {
	var pc *ParserContext
	if result != nil {
		pc = result.Context
	}
	return NodeEmitter{
		Root:     root,
		FilePath: filePath,
		FileID:   fileID,
		Language: language,
		Result:   result,
		Seen:     make(map[string]bool),
		Context:  pc,
	}
}

// InitNodeID applies parser context to node before generating its ID.
// 参数 node 为待初始化节点；返回补齐上下文后的节点 ID。
func (e *NodeEmitter) InitNodeID(node *Node) string {
	if node == nil {
		return ""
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
	ApplyParserContextToNode(node, e.Context)
	node.InitID()
	return node.ID
}

// ToNodeID applies parser context to ToNode before generating its ID.
// 参数 to 为待编码目标；返回 context-aware 节点 ID。
func (e *NodeEmitter) ToNodeID(to ToNode) string {
	return ToNodeIDWithContext(to, e.Context)
}

// NewNode 创建节点对象但不写入结果集。
// 参数用于描述节点基础信息；返回值为已补齐默认上下文和 ID 的节点。
func (e *NodeEmitter) NewNode(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any, argCount *int) *Node {
	toNode := ToNode{
		FilePath:   e.FilePath,
		Name:       name,
		NodeKind:   kind,
		StartLine:  startLine,
		StartCol:   startCol,
		PkgName:    e.PkgName,
		TypeName:   typeName,
		ArgCount:   argCount,
		IsResolved: true,
	}
	id := e.ToNodeID(toNode)
	node := &Node{
		ID:        id,
		Kind:      kind,
		Name:      name,
		FilePath:  e.FilePath,
		StartLine: startLine,
		StartCol:  startCol,
		EndLine:   endLine,
		EndCol:    endCol,
		Language:  e.Language,
		Meta:      meta,
		ArgCount:  argCount,
		PkgName:   e.PkgName,
		TypeName:  typeName,
	}
	ApplyParserContextToNode(node, e.Context)
	node.UpdateQualName(name, kind)
	return node
}

// NewDefinesEdge 创建 defines 边但不写入结果集。
// 参数 nodeID 为已构造节点 ID，line 为源码行号；返回已补齐上下文的边。
func (e *NodeEmitter) NewDefinesEdge(nodeID string, line int) *Edge {
	toNode := ToNode{ID: nodeID, IsResolved: true}
	edge := MakeEdge(e.FileID, toNode, EdgeDefines, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// NewNodeAndDefines 创建节点及其 defines 边但不写入结果集。
// 返回值包含节点和边，调用方必须通过 ExtractionResult 写入。
func (e *NodeEmitter) NewNodeAndDefines(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any, argCount *int) NodeEdgePair {
	node := e.NewNode(kind, name, startLine, startCol, endLine, endCol, typeName, meta, argCount)
	return NodeEdgePair{Node: node, Edge: e.NewDefinesEdge(node.ID, startLine)}
}

// NewMemberOfEdge 创建 member_of 边但不写入结果集。
// 参数 memberID/typeID 为成员和所属类型 ID；返回已补齐上下文的边。
func (e *NodeEmitter) NewMemberOfEdge(memberID, typeID string, line int) *Edge {
	toNode := ToNode{ID: typeID, IsResolved: true}
	edge := MakeEdge(memberID, toNode, EdgeMemberOf, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// NewCallResolved 创建已解析 calls 边但不写入结果集。
// 参数 callerID/calleeID 为调用方和被调方 ID；返回已补齐上下文的边。
func (e *NodeEmitter) NewCallResolved(callerID, calleeID string, line int, argCount *int) *Edge {
	toNode := ToNode{ID: calleeID, IsResolved: true, ArgCount: argCount}
	edge := MakeEdge(callerID, toNode, EdgeCalls, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// NewCallUnresolved 创建未解析 calls 边但不写入结果集。
// 参数 callerID 为调用方 ID，toNode 为未解析目标；返回已补齐上下文的边。
func (e *NodeEmitter) NewCallUnresolved(callerID string, toNode ToNode, line int) *Edge {
	ApplyParserContextToToNode(&toNode, e.Context)
	edge := MakeEdge(callerID, toNode, EdgeCalls, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// NewEdge 创建任意类型边但不写入结果集。
// 参数 from/to/kind/line 描述边事实；返回已补齐上下文的边。
func (e *NodeEmitter) NewEdge(from string, to ToNode, kind EdgeKind, line int) *Edge {
	ApplyParserContextToToNode(&to, e.Context)
	edge := MakeEdge(from, to, kind, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// NewNodeWithMeta 创建带元数据节点但不写入结果集。
// 参数 meta 为空时自动初始化；返回已补齐上下文和 ID 的节点。
func (e *NodeEmitter) NewNodeWithMeta(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any) *Node {
	if meta == nil {
		meta = make(map[string]any)
	}
	return e.NewNode(kind, name, startLine, startCol, endLine, endCol, typeName, meta, nil)
}

// PrepareNodeObj 补齐预构造节点的默认字段但不写入结果集。
// 参数 node 为待补齐节点；返回同一节点指针，nil 输入返回 nil。
func (e *NodeEmitter) PrepareNodeObj(node *Node) *Node {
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
			FilePath:   e.FilePath,
			Name:       node.Name,
			NodeKind:   node.Kind,
			StartLine:  node.StartLine,
			StartCol:   node.StartCol,
			PkgName:    e.PkgName,
			TypeName:   node.TypeName,
			ArgCount:   node.ArgCount,
			IsResolved: true,
		}
		node.ID = e.ToNodeID(toNode)
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	ApplyParserContextToNode(node, e.Context)
	node.UpdateQualName(node.Name, node.Kind)
	return node
}

// PrepareEdgeObj 补齐预构造边的默认字段但不写入结果集。
// 参数 edge 为待补齐边；返回同一边指针，nil 输入返回 nil。
func (e *NodeEmitter) PrepareEdgeObj(edge *Edge) *Edge {
	if edge == nil {
		return nil
	}
	if edge.SourceFile == "" {
		edge.SourceFile = e.FilePath
	}
	ApplyParserContextToEdge(edge, e.Context)
	return edge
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
