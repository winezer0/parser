package basetypes

// NodeEmitter 节点/边发射辅助器，消除各语言提取器中重复的 Node 构造 + 边创建代码
// 使用方式：各语言 Extract() 中创建 NodeEmitter 实例，传入所有 emitXxx 函数
type NodeEmitter struct {
	FilePath string // 当前文件路径
	FileID   string // 文件节点 ID
	Language string // 语言标识（"go"/"python"/"csharp"...）
	Result   *ExtractionResult
	Seen     map[string]bool // 文件级去重映射
}

// NewNodeEmitter 创建发射器并自动添加文件节点到 result
func NewNodeEmitter(filePath string, fileID string, language string, result *ExtractionResult) NodeEmitter {
	return NodeEmitter{
		FilePath: filePath, FileID: fileID,
		Language: language, Result: result,
		Seen: make(map[string]bool),
	}
}

// AddNode 创建并添加一个节点
// 自动完成：BuildNodeID + 计算 UID + 填充 Language/FilePath
// 等价于：
//
//	id := BuildNodeID(filePath, startLine, 0, kind, name)
//	result.Nodes = append(result.Nodes, &Node{
//	    ID: id, UID: md5(...), Kind: kind, Name: name,
//	    FilePath: filePath, StartLine: startLine, EndLine: endLine,
//	    Language: language,
//	})
func (e *NodeEmitter) AddNode(kind NodeKind, name string, startLine, endLine int, meta map[string]any, argCount *int) string {
	id := BuildNodeID(e.FilePath, startLine, 0, kind, name)
	n := &Node{
		ID: id, Kind: kind, Name: name,
		FilePath: e.FilePath, StartLine: startLine, EndLine: endLine,
		Language: e.Language, Meta: meta, ArgCount: argCount,
	}
	n.CalcNodeUID() // 计算并设置 UID
	e.Result.Nodes = append(e.Result.Nodes, n)
	return id
}

// findNodeUID 根据节点 ID 查找已创建节点的 UID。 TODO 优化为 map 查找
// 在提取阶段，所有节点在边之前创建，因此边创建时 From 节点的 UID 已可用。
func (e *NodeEmitter) findNodeUID(nodeID string) string {
	for _, n := range e.Result.Nodes {
		if n.ID == nodeID && n.UID != "" {
			return n.UID
		}
	}
	return ""
}

// AddDefinesEdge 添加 defines 边，自动填充 FromUID。
func (e *NodeEmitter) AddDefinesEdge(nodeID string, line int) {
	e.Result.Edges = append(e.Result.Edges, MakeEdge(
		e.FileID, e.findNodeUID(e.FileID),
		ToNode{ID: nodeID, IsResolved: true}, EdgeDefines, e.FilePath, line,
	))
}

// AddNodeAndDefines 一步完成 AddNode + AddDefinesEdge（最常见的组合模式）
// 适用场景：function/method/type/var/const 等顶层声明的发射
func (e *NodeEmitter) AddNodeAndDefines(kind NodeKind, name string, startLine, endLine int, meta map[string]any, argCount *int) string {
	id := e.AddNode(kind, name, startLine, endLine, meta, argCount)
	e.AddDefinesEdge(id, startLine)
	return id
}

// AddMemberOfEdge 添加 member_of 边，自动填充 FromUID。
func (e *NodeEmitter) AddMemberOfEdge(memberID, typeID string, line int) {
	e.Result.Edges = append(e.Result.Edges, MakeEdge(
		memberID, e.findNodeUID(memberID),
		ToNode{ID: typeID, IsResolved: true}, EdgeMemberOf, e.FilePath, line,
	))
}

// AddCallResolved 添加已解析的 calls 边，自动填充 FromUID。
func (e *NodeEmitter) AddCallResolved(callerID, calleeID string, line int, argCount *int) {
	e.Result.Edges = append(e.Result.Edges, MakeEdge(
		callerID, e.findNodeUID(callerID),
		ToNode{ID: calleeID, IsResolved: true, ArgCount: argCount},
		EdgeCalls, e.FilePath, line,
	))
}

// AddCallUnresolved 添加未解析的 calls 边，自动填充 FromUID。
func (e *NodeEmitter) AddCallUnresolved(callerID string, toNode ToNode, line int) {
	e.Result.Edges = append(e.Result.Edges, MakeEdge(
		callerID, e.findNodeUID(callerID), toNode, EdgeCalls, e.FilePath, line,
	))
}

// AddEdge 添加任意类型边，自动填充 FromUID。
func (e *NodeEmitter) AddEdge(from string, to ToNode, kind EdgeKind, line int) {
	e.Result.Edges = append(e.Result.Edges, MakeEdge(from, e.findNodeUID(from), to, kind, e.FilePath, line))
}

// AddNodeWithMeta 创建节点并附加元数据（便捷版）
func (e *NodeEmitter) AddNodeWithMeta(kind NodeKind, name string, startLine, endLine int, meta map[string]any) string {
	if meta == nil {
		meta = make(map[string]any)
	}
	return e.AddNode(kind, name, startLine, endLine, meta, nil)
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
