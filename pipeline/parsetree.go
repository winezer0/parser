package pipeline

import (
	"sync/atomic"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// ParseTree 带引用计数的解析树句柄
// 封装 tree-sitter 语法树以及对应的源码字节数据，由语言提取器生成。
// 索引器会将该实例分发给各类提取器、后置解析器使用，每个使用者完成后需调用释放接口减少引用计数。
//
// 生命周期说明：实例创建时引用计数默认为 1。
// 若使用者需要长期持有该句柄（如跨调用缓存），必须调用 Acquire 增加引用，使用完毕调用 Release 减少引用。
// 单次读取、用完即弃的场景无需操作计数，由创建方统一释放即可。
//
// 并发安全：语法树解析完成后数据不可变，支持并发读取；但不允许并发执行关闭操作。
// 引用计数的增减基于原子操作，当引用计数归 0 时，资源只会执行一次关闭释放。
type ParseTree struct {
	tree *tsitter.Tree // tree-sitter 原始语法树
	src  []byte        // 对应的源码字节流
	lang string        // 对应的编程语言名称
	refs atomic.Int32  // 原子引用计数器
}

// 编译期确保 *ParseTree 实现 basetypes.ParseTreeHandle 接口
var _ basetypes.ParseTreeHandle = (*ParseTree)(nil)

// NewParseTree 对已完成解析的 tree-sitter 语法树进行封装，关联源码字节数据与语言标识
// 返回的句柄初始引用计数为 1，创建方使用完毕后必须调用 Close 或 Release 释放资源
func NewParseTree(tree *tsitter.Tree, src []byte, lang string) *ParseTree {
	pt := &ParseTree{tree: tree, src: src, lang: lang}
	pt.refs.Store(1)
	return pt
}

// Tree 获取底层原生语法树实例
// 若当前解析树已被关闭，则返回 nil
func (pt *ParseTree) Tree() *tsitter.Tree {
	if pt == nil {
		return nil
	}
	return pt.tree
}

// Source 返回解析树对应的原始源码字节数组
// 该切片为原始引用，禁止进行修改操作
func (pt *ParseTree) Source() []byte {
	if pt == nil {
		return nil
	}
	return pt.src
}

// Lang 返回当前解析树对应的语言标识（如 go、typescript 等）
func (pt *ParseTree) Lang() string {
	if pt == nil {
		return ""
	}
	return pt.lang
}

// Acquire 引用计数加一
// 每一次 Acquire 调用，都必须配对使用 Release 释放
func (pt *ParseTree) Acquire() {
	if pt == nil {
		return
	}
	pt.refs.Add(1)
}

// Release 引用计数减一，计数归零时关闭底层语法树资源
// 支持传入 nil 调用，调用安全无异常
func (pt *ParseTree) Release() {
	if pt == nil {
		return
	}
	if pt.refs.Add(-1) <= 0 {
		if pt.tree != nil {
			pt.tree.Close()
			pt.tree = nil
		}
	}
}

// Close 是 Release 的别名实现
// 适配 io.Closer 通用接口，方便搭配 defer 语句统一释放资源
func (pt *ParseTree) Close() {
	pt.Release()
}

// HasParseErrors 判断语法树中是否存在解析错误节点（ERROR 或 MISSING 节点）
// 若 ParseTree 为空则直接返回 false。部分非 Go 语言提取器会主动丢弃语法树，
// 此设计可避免因无语法树而误判为存在解析错误
func (pt *ParseTree) HasParseErrors() bool {
	if pt == nil || pt.tree == nil {
		return false
	}
	root := pt.tree.RootNode()
	if root == nil {
		return false
	}
	return root.HasError()
}

// CountParseErrors 统计语法树内所有 ERROR、MISSING 类型错误节点总数
// 用于生成解析错误量化指标，方便索引健康检测模块定位问题文件
// 解析树为空时直接返回 0
func (pt *ParseTree) CountParseErrors() int {
	if pt == nil || pt.tree == nil {
		return 0
	}
	root := pt.tree.RootNode()
	if root == nil {
		return 0
	}
	count := 0
	walkParseErrors(root, &count)
	return count
}

// nodeTypeError 错误类型
const nodeTypeError = "ERROR"

// walkParseErrors 递归遍历语法树所有节点，累加错误节点数量
func walkParseErrors(n *tsitter.Node, count *int) {
	if n == nil {
		return
	}
	if n.Type() == nodeTypeError || n.IsMissing() {
		*count++
	}
	childCount := int(n.ChildCount())
	for i := 0; i < childCount; i++ {
		walkParseErrors(n.Child(i), count)
	}
}
