package basetypes

// Extractor 代码提取器接口，负责从单个源码文件中解析生成图节点与关联边 注意，只需实现供跨文件关联的项，不要猜测关联文件
type Extractor interface {
	// Language 返回当前提取器对应的编程语言名称
	Language() string
	// Extensions 返回该语言对应的匹配规则（文件后缀/特定文件名）
	Extensions() []string
	// Extract 执行文件解析，输出节点、边等提取结果
	Extract(filePath string, src []byte) (*ExtractionResult, error)
}

// ExtractionResult 单文件提取结果结构体
// 存放解析得到的图节点、关联边，以及可选的语法解析树句柄
//
// 规则说明：
// 当 Tree 字段不为空时，索引器需在该文件所有后续处理流程执行完毕后统一释放解析树资源。
// 若后续流程不再依赖语法树，对应语言提取器可将 Tree 置空，并自行在内部关闭语法树；
// 这类场景下流程会自动降级为正则匹配兜底方案。
type ExtractionResult struct {
	Nodes []*Node          // 解析得到的图节点集合
	Edges []*Edge          // 节点之间的关联边集合
	Tree  ParseTreeHandle  // 关联的语法解析树句柄（可选，接口类型，具体实现由 pipeline 包提供）

	// ConstValues 用于存放所有常量节点（KindConstant）的字面量值，
	// 仅收录右侧为字符串、数字字面量的常量。索引器会将这些数据持久化到
	// 可查询的常量值附属表中（该数据不存入 gob 格式的元数据块）。
	// 以常量节点 ID 作为键；若当前语言/文件中不存在字面量常量，则该集合为空。
	ConstValues []ConstValue
}

// ConstValue 单个常量的持久化字面量数据：包含常量节点ID、所属文件路径（用于按文件维度清理数据）
// 以及常量的原始字面值文本。
type ConstValue struct {
	NodeID   string // 常量节点唯一ID
	FilePath string // 常量所在文件路径
	Value    string // 常量字面量文本
}

// PreParser 提取器可选扩展能力：tree-sitter语法解析前执行源码改写钩子
// 用于抹平干扰语法解析的特殊语法结构（例如C系预编译条件指令会割裂外层声明），且不会丢弃任何源码内容
//
// 实现强制约束：必须严格保持字节偏移与行数完全不变
// 返回的字节切片长度与入参完全一致、所有换行符位置不变，保证后续提取的节点区间、行号、定位逻辑字节级精准；
// 返回nil代表无需改写源码。
//
// 该钩子作为独立、语言无关通用接口，而非各语言内部私有逻辑：
// 任意提取器只需实现该接口即可启用，统一的偏移无损改写逻辑可跨语言复用。
type PreParser interface {
	PreParse(src []byte) []byte
}

// ApplyPreParse 执行前置改写：若提取器实现PreParser接口且钩子返回非nil改写内容，则返回改写后源码；否则原样返回原始源码
// 默认无改写逻辑，提取器按需实现接口即可开启，未实现的提取器行为无任何变更
func ApplyPreParse(e Extractor, src []byte) []byte {
	if pp, ok := e.(PreParser); ok {
		if rewritten := pp.PreParse(src); rewritten != nil {
			return rewritten
		}
	}
	return src
}
