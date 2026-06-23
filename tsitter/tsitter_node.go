package tsitter

import (
	"sync"
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Node 对底层 *ts.Node 进行封装，对外提供兼容旧版 smacker 风格的方法名
// 节点生命周期与所属语法树保持一致；该结构体基于单个 C 结构体字段实现，值拷贝开销极低
type Node struct {
	// 底层原生 Tree-sitter 节点实例
	inner ts.Node

	// 标记节点是否为有效实例，区分零值与真实节点
	valid bool

	// langKey：当前节点所属语言的稳定 C 指针标识
	// 从根节点开始逐层向下传递，让 Type() 方法可通过语言对照表解析节点类型
	// 全程无需调用 CGO、也不产生内存分配，提升性能
	// 该字段为空表示未标记语言，此时 Type() 会自动推导语言（性能略低，但结果正常）
	langKey unsafe.Pointer
}

// WrapNode 将新版 API 的原生节点封装为当前适配层 Node 对象
// 提前解析并绑定语言标识，保证后续节点遍历操作全程无内存分配
func WrapNode(n ts.Node) *Node {
	return &Node{inner: n, valid: true, langKey: unsafe.Pointer(n.Language().Inner)}
}

// WrapVal 封装从当前节点延伸出的原生 ts.Node（如查询捕获节点）
// 继承源节点的语言标识，确保新节点及其子节点调用 Type() 时
// 无需 CGO 调用，也不会产生内存分配
func (n *Node) WrapVal(c ts.Node) *Node {
	return &Node{inner: c, valid: true, langKey: n.langKey}
}

// SetInner 覆盖当前对象内部封装的原生 ts.Node，并将节点标记为有效状态
// 支持从对象池/底层切片复用已有 Node 实例，避免每次查询匹配都新建对象分配内存
// 参考实现：parser/treesitter_node.go 中的 EachMatch 方法
// 注意：该方法要求调用方保证当前实例已存在，**不可在空指针上调用**
func (n *Node) SetInner(inner ts.Node) {
	n.inner = inner
	n.valid = true
}

// wrap 封装由当前节点遍历得到的可空原生 *ts.Node，继承当前节点的语言标识
// 保证整棵语法树遍历过程中，调用 Type() 无内存分配
// 输入为空时直接返回 nil
func (n *Node) wrap(c *ts.Node) *Node {
	if c == nil {
		return nil
	}
	return &Node{inner: *c, valid: true, langKey: n.langKey}
}

// Inner 返回底层原生 ts.Node 指针
// 仅供 parser 包内部查询执行逻辑使用
func (n *Node) Inner() *ts.Node {
	if n == nil || !n.valid {
		return nil
	}
	return &n.inner
}

// Type 返回节点类型名称（如 identifier、function_declaration 等）
func (n *Node) Type() string { return internedKind(n.inner, n.langKey) }

// Content 获取节点对应的 UTF-8 文本内容，基于原始源码切片取值
func (n *Node) Content(src []byte) string { return n.inner.Utf8Text(src) }

// StartPoint 返回节点起始行列位置
func (n *Node) StartPoint() Point { return fromTSPoint(n.inner.StartPosition()) }

// EndPoint 返回节点结束位置（指向节点内容的下一个字符位置）
func (n *Node) EndPoint() Point { return fromTSPoint(n.inner.EndPosition()) }

// StartByte 返回节点在源码中的起始字节偏移量
func (n *Node) StartByte() uint32 { return uint32(n.inner.StartByte()) }

// EndByte 返回节点在源码中的结束字节偏移量（指向内容下一字节）
func (n *Node) EndByte() uint32 { return uint32(n.inner.EndByte()) }

// ChildCount 返回子节点总数（包含命名节点与匿名节点）
func (n *Node) ChildCount() uint32 { return uint32(n.inner.ChildCount()) }

// NamedChildCount 返回命名子节点数量
func (n *Node) NamedChildCount() uint32 { return uint32(n.inner.NamedChildCount()) }

// Child 获取指定索引位置的子节点（包含命名、匿名节点），索引非法则返回 nil
func (n *Node) Child(i int) *Node {
	if i < 0 {
		return nil
	}
	return n.wrap(n.inner.Child(uint(i)))
}

// NamedChild 获取指定索引位置的**命名子节点**，索引非法则返回 nil
func (n *Node) NamedChild(i int) *Node {
	if i < 0 {
		return nil
	}
	return n.wrap(n.inner.NamedChild(uint(i)))
}

// ChildByFieldName 根据字段名查找对应子节点，无匹配则返回 nil
func (n *Node) ChildByFieldName(name string) *Node {
	return n.wrap(n.inner.ChildByFieldName(name))
}

// FieldNameForChild 获取指定索引子节点对应的字段名，无字段则返回空字符串
func (n *Node) FieldNameForChild(i int) string {
	if i < 0 {
		return ""
	}
	return n.inner.FieldNameForChild(uint32(i))
}

// Parent 获取当前节点的父节点，根节点无父节点则返回 nil
func (n *Node) Parent() *Node { return n.wrap(n.inner.Parent()) }

// NextSibling 获取下一个同级节点（包含命名、匿名节点），无则返回 nil
func (n *Node) NextSibling() *Node { return n.wrap(n.inner.NextSibling()) }

// PrevSibling 获取上一个同级节点（包含命名、匿名节点），无则返回 nil
func (n *Node) PrevSibling() *Node { return n.wrap(n.inner.PrevSibling()) }

// NextNamedSibling 获取下一个**命名**同级节点，无则返回 nil
func (n *Node) NextNamedSibling() *Node { return n.wrap(n.inner.NextNamedSibling()) }

// PrevNamedSibling 获取上一个**命名**同级节点，无则返回 nil
func (n *Node) PrevNamedSibling() *Node { return n.wrap(n.inner.PrevNamedSibling()) }

// IsNamed 判断当前节点是否为语法规则里的命名节点
func (n *Node) IsNamed() bool { return n.inner.IsNamed() }

// IsMissing 判断该节点是否为解析器为修复语法错误而自动补入的缺失节点
func (n *Node) IsMissing() bool { return n.inner.IsMissing() }

// IsError 判断当前节点是否为语法错误生成的专用 ERROR 节点
func (n *Node) IsError() bool { return n.inner.IsError() }

// HasError 判断当前节点的子树中是否包含语法错误节点
func (n *Node) HasError() bool { return n.inner.HasError() }

// String 返回节点对应的 S 表达式字符串，用于直观查看语法树结构
func (n *Node) String() string { return n.inner.ToSexp() }

// Id 获取底层节点稳定数值标识
// 可安全作为 map 键使用；同一原生节点多次封装后，该值始终保持一致
// 补充说明：当前适配层每次遍历都会新建 *Node 实例，因此不能依靠指针判断唯一性，改用该ID做唯一标识
func (n *Node) Id() uintptr {
	if n == nil {
		return 0
	}
	return n.inner.Id()
}

// Equal 判断两个封装节点是否对应底层同一个 Tree-sitter 原生节点
// 不建议直接使用指针 == 对比：节点遍历过程中会频繁新建封装实例，指针地址不具备参考意义
func (n *Node) Equal(other *Node) bool {
	if n == nil || other == nil {
		return n == other
	}
	return n.inner.Equals(other.inner)
}

// kindTables 节点类型名全局缓存表：按语言维度缓存所有节点类型名称
// 背景与优化说明：
// Tree-sitter 每种语言的节点类型总数固定且数量少（通常不足300个）。
// 原生接口 ts.Node.Kind() 每次调用都会触发 CGO 跨层调用，同时新建 Go 字符串，
// 在海量节点遍历场景下，该字符串转换逻辑曾占整体内存分配量的约22%，属于显著性能瓶颈。
// 优化方案：每种语言仅一次性构建完整类型名称对照表，后续查询直接通过数组索引取值，
// 实现 **零 CGO 调用、零内存分配**。
//
// 存储键：底层 C 语言层 TSLanguage 指针（同一份语法库指针永久唯一、稳定不变）
// 选用 sync.Map：项目支持多语言、多协程并发解析，原生并发安全字典适配高并发读写场景
var kindTables sync.Map // 键：unsafe.Pointer(*C.TSLanguage)  值：[]string

// internedKind 从当前语言的节点类型缓存表中读取节点名称
// 首次使用该语言时自动全量构建缓存，功能等价于原生 ts.Node.Kind()
// 原理：底层 ts_node_type 本质就是通过语言实例+符号ID 查找名称
// 兜底逻辑：符号ID越界时，降级使用原生 Kind() 方法（标准语法库不会出现该情况）
func internedKind(n ts.Node, key unsafe.Pointer) string {
	// key 是节点的语言标识，会在包装时被标记。
	//如果 key 为 nil，则表示该节点是在未标记路径上构建的需要以较慢的方式推导，以确保 Type() 还能返回正确的结果。
	if key == nil {
		key = unsafe.Pointer(n.Language().Inner)
	}
	id := n.KindId()
	v, ok := kindTables.Load(key)
	if !ok {
		lang := n.Language()
		cnt := lang.NodeKindCount()
		names := make([]string, cnt)
		for i := uint32(0); i < cnt; i++ {
			names[i] = lang.NodeKindForId(uint16(i))
		}
		v, _ = kindTables.LoadOrStore(key, names)
	}
	names := v.([]string)
	if int(id) < len(names) {
		return names[id]
	}
	return n.Kind()
}
