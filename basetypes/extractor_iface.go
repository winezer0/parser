package basetypes

// Extractor 代码提取器接口，负责从单个源码文件中解析生成图节点与关联边 注意，只需实现供跨文件关联的项，不要猜测关联文件
type Extractor interface {
	// Language 返回当前提取器对应的编程语言名称
	Language() string
	// Extensions 返回该语言对应的匹配规则（文件后缀/特定文件名）
	Extensions() []string
	// Extract 执行文件解析，输出节点、边等提取结果
	Extract(filePath string, src []byte, pc *ParserContext) (*ExtractionResult, error)
}

// ConstValue 单个常量的持久化字面量数据：包含常量节点ID、所属文件路径（用于按文件维度清理数据）
// 以及常量的原始字面值文本。
type ConstValue struct {
	NodeID   string // 常量节点唯一ID
	FilePath string // 常量所在文件路径
	Value    string // 常量字面量文本
}

// ExtractionResult 单文件提取结果结构体
// 存放解析得到的图节点、关联边，以及可选的语法解析树句柄
//
// 规则说明：
// 当 Tree 字段不为空时，索引器需在该文件所有后续处理流程执行完毕后统一释放解析树资源。
// 若后续流程不再依赖语法树，对应语言提取器可将 Tree 置空，并自行在内部关闭语法树；
// 这类场景下流程会自动降级为正则匹配兜底方案。
type ExtractionResult struct {
	Nodes []*Node         // 解析得到的图节点集合
	Edges []*Edge         // 节点之间的关联边集合
	Tree  ParseTreeHandle // 关联的语法解析树句柄（可选，接口类型，具体实现由 pipeline 包提供）
	// Context 是 parser 只读上下文的结果级兜底入口。
	// 该字段不序列化，只用于 AddNode/AddEdge 自动补充上下文字段与元数据。
	Context *ParserContext `json:"-"`

	// ConstValues 用于存放所有常量节点（KindConstant）的字面量值，
	// 仅收录右侧为字符串、数字字面量的常量。索引器会将这些数据持久化到
	// 可查询的常量值附属表中（该数据不存入 gob 格式的元数据块）。
	// 以常量节点 ID 作为键；若当前语言/文件中不存在字面量常量，则该集合为空。
	ConstValues []*ConstValue
}

// NodeEdgePair 表示由构造器一次生成的节点和关联边。
type NodeEdgePair struct {
	Node *Node
	Edge *Edge
}

// InitNodeID 使用结果级 ParserContext 补齐节点并初始化 ID。
// 参数 n 为待初始化节点；返回补齐后的节点 ID。
func (r *ExtractionResult) InitNodeID(n *Node) string {
	if n == nil {
		return ""
	}
	ApplyParserContextToNode(n, r.Context)
	n.InitID()
	return n.ID
}

// ToNodeID 使用结果级 ParserContext 生成边目标 ID。
// 参数 to 为待编码目标；返回补充上下文后的节点 ID。
func (r *ExtractionResult) ToNodeID(to ToNode) string {
	if r == nil {
		return to.ToNodeID()
	}
	return ToNodeIDWithContext(to, r.Context)
}

func (r *ExtractionResult) AddNode(n *Node) {
	if n == nil {
		return
	}
	ApplyParserContextToNode(n, r.Context)
	r.Nodes = append(r.Nodes, n)
}

// AddPreparedNode 写入已由构造器补齐默认字段的节点，并返回节点 ID。
func (r *ExtractionResult) AddPreparedNode(n *Node) string {
	if n == nil {
		return ""
	}
	r.AddNode(n)
	return n.ID
}

// AddEdge 追加单条边到结果集
func (r *ExtractionResult) AddEdge(e *Edge) {
	if e == nil {
		return
	}
	ApplyParserContextToEdge(e, r.Context)
	NormalizeEdge(e)
	key := StableEdgeSignature(e)
	for _, existing := range r.Edges {
		if StableEdgeSignature(existing) == key {
			mergeDuplicateEdge(existing, e)
			return
		}
	}
	r.Edges = append(r.Edges, e)
}

// AddNodeEdge 写入已构造好的节点和关联边，并返回节点 ID。
func (r *ExtractionResult) AddNodeEdge(pair NodeEdgePair) string {
	r.AddNode(pair.Node)
	r.AddEdge(pair.Edge)
	if pair.Node == nil {
		return ""
	}
	return pair.Node.ID
}

// AddConstValue 追加一条常量键值记录
func (r *ExtractionResult) AddConstValue(c *ConstValue) {
	// 简单校验：节点ID非空才存入，过滤无效数据
	if c.NodeID == "" {
		return
	}
	r.ConstValues = append(r.ConstValues, c)
}
