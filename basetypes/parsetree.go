package basetypes

// ParseTreeHandle 语法解析树句柄的抽象接口
// 具体实现由 pipeline 包基于 tree-sitter CGO 提供，basetypes 仅定义行为契约。
//
// 设计目的：
//   - basetypes 作为核心类型包，不应引入 CGO 依赖；
//   - 索引器等外部模块仅需通过此接口获取解析错误信息、管控句柄生命周期；
//   - 无需感知底层 tree-sitter 语法树的实现细节。
type ParseTreeHandle interface {
	// Source 返回解析树对应的原始源码字节数组
	Source() []byte

	// Lang 返回当前解析树对应的语言标识（如 go、typescript 等）
	Lang() string

	// HasParseErrors 判断语法树中是否存在解析错误节点
	// 若句柄为 nil 则返回 false
	HasParseErrors() bool

	// CountParseErrors 统计语法树内所有 ERROR、MISSING 类型错误节点总数
	// 句柄为 nil 时返回 0
	CountParseErrors() int

	// Acquire 引用计数加一，每次 Acquire 必须配对 Release
	Acquire()

	// Release 引用计数减一，归零时自动释放底层资源
	Release()

	// Close 是 Release 的别名，适配 io.Closer 接口
	Close()
}
