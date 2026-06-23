package tsitter

import (
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Tree 对底层 *ts.Tree 语法树对象进行封装
type Tree struct {
	inner *ts.Tree
}

// WrapTree 将底层原生语法树封装为当前适配层 Tree 对象，仅供 parser 包内部使用
func WrapTree(t *ts.Tree) *Tree { return &Tree{inner: t} }

// Inner 返回底层原生 *ts.Tree 指针，仅限内部逻辑调用
func (t *Tree) Inner() *ts.Tree { return t.inner }

// RootNode 获取语法树根节点
// 提前绑定语言标识，整棵树遍历查询节点类型时无需 CGO 调用
func (t *Tree) RootNode() *Node {
	root := t.inner.RootNode()
	if root == nil {
		return nil
	}
	return &Node{
		inner:   *root,
		valid:   true,
		langKey: unsafe.Pointer(root.Language().Inner),
	}
}

// Close 释放语法树占用的 C 层资源，避免内存泄漏
func (t *Tree) Close() {
	if t != nil && t.inner != nil {
		t.inner.Close()
		t.inner = nil
	}
}
