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
// ?? node ???????????????? ID?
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
// ?? to ????????? context-aware ????? ID?
func (e *NodeEmitter) ToNodeID(to ToNode) string {
	return ToNodeIDWithContext(to, e.Context)
}

// AddNode 创建并添加一个节点
// 自动完成：ToNode{...}.ToNodeID() + 填充 PkgName/TypeName/QualName/Language/FilePath/StartCol/EndCol
func (e *NodeEmitter) AddNode(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any, argCount *int) string {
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

	e.Result.AddNode(node)
	return id
}

// AddDefinesEdge 添加 defines 边，自动填充 FromUID。
func (e *NodeEmitter) AddDefinesEdge(nodeID string, line int) {
	toNode := ToNode{ID: nodeID, IsResolved: true}
	edge := MakeEdge(e.FileID, toNode, EdgeDefines, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
}

// AddNodeAndDefines 一步完成 AddNode + AddDefinesEdge（最常见的组合模式）
// 适用场景：function/method/type/var/const 等顶层声明的发射
func (e *NodeEmitter) AddNodeAndDefines(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any, argCount *int) string {
	id := e.AddNode(kind, name, startLine, startCol, endLine, endCol, typeName, meta, argCount)
	e.AddDefinesEdge(id, startLine)
	return id
}

// AddMemberOfEdge 添加 member_of 边，自动填充 FromUID。
func (e *NodeEmitter) AddMemberOfEdge(memberID, typeID string, line int) {
	toNode := ToNode{ID: typeID, IsResolved: true}
	edge := MakeEdge(memberID, toNode, EdgeMemberOf, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
}

// AddCallResolved 添加已解析的 calls 边，自动填充 FromUID。
func (e *NodeEmitter) AddCallResolved(callerID, calleeID string, line int, argCount *int) {
	toNode := ToNode{ID: calleeID, IsResolved: true, ArgCount: argCount}
	edge := MakeEdge(callerID, toNode, EdgeCalls, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
}

// AddCallUnresolved 添加未解析的 calls 边，自动填充 FromUID。
func (e *NodeEmitter) AddCallUnresolved(callerID string, toNode ToNode, line int) {
	ApplyParserContextToToNode(&toNode, e.Context)
	edge := MakeEdge(callerID, toNode, EdgeCalls, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
}

// AddEdge 添加任意类型边，自动填充 FromUID。
func (e *NodeEmitter) AddEdge(from string, to ToNode, kind EdgeKind, line int) {
	ApplyParserContextToToNode(&to, e.Context)
	edge := MakeEdge(from, to, kind, e.FilePath, line)
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
}

// AddNodeWithMeta 创建节点并附加元数据（便捷版）
func (e *NodeEmitter) AddNodeWithMeta(kind NodeKind, name string, startLine, startCol, endLine, endCol int, typeName string, meta map[string]any) string {
	if meta == nil {
		meta = make(map[string]any)
	}
	return e.AddNode(kind, name, startLine, startCol, endLine, endCol, typeName, meta, nil)
}

// AddNodeObj 通过 NodeEmitter 统一入口添加预构造的节点
// 自动填充：PkgName / Language / FilePath（若为空）
// 返回节点 ID（若 node.ID 为空则自动生成）
func (e *NodeEmitter) AddNodeObj(node *Node) string {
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
	e.Result.AddNode(node)
	return node.ID
}

// AddEdgeObj 通过 NodeEmitter 统一入口添加预构造的边
// 自动填充：SourceFile（若为空）
func (e *NodeEmitter) AddEdgeObj(edge *Edge) {
	if edge == nil {
		return
	}
	if edge.SourceFile == "" {
		edge.SourceFile = e.FilePath
	}
	ApplyParserContextToEdge(edge, e.Context)
	e.Result.AddEdge(edge)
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
