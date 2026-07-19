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

// ContextExtractor 是支持 parser 上下文输入的可选提取器接口。
//
// 入参说明：
//   - filePath 是当前文件路径。
//   - src 是当前文件源码。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
type ContextExtractor interface {
	// Language 返回当前提取器对应的编程语言名称
	Language() string
	// Extensions 返回该语言对应的匹配规则（文件后缀/特定文件名）
	Extensions() []string
	// Extract 执行文件解析，输出节点、边等提取结果
	Extract(filePath string, src []byte, pc *ParserContext) (*ExtractionResult, error)
	// Extract 执行文件解析，输出节点、边等提取结果
	ExtractWithContext(filePath string, src []byte, pc *ParserContext) (*ExtractionResult, error)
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

// AddNode 追加单个节点到结果集
func (r *ExtractionResult) AddNode(n *Node) {
	if n == nil {
		return
	}
	ApplyParserContextToNode(n, r.Context)
	r.Nodes = append(r.Nodes, n)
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

// AddConstValue 追加一条常量键值记录
func (r *ExtractionResult) AddConstValue(c *ConstValue) {
	// 简单校验：节点ID非空才存入，过滤无效数据
	if c.NodeID == "" {
		return
	}
	r.ConstValues = append(r.ConstValues, c)
}
