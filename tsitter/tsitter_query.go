package tsitter

import (
	"errors"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Query 封装编译后的 Tree-sitter 查询规则
// 提前缓存捕获名称，实现通过ID查名称为O(1)复杂度，且无需调用CGO
type Query struct {
	inner *ts.Query // 底层原生查询实例
	names []string  // 预缓存的捕获名称列表
}

// NewQuery 根据查询语句与目标语言编译生成查询对象
// 参数顺序对齐旧版接口（查询文本、语言实例），适配各语言适配子包调用习惯
func NewQuery(pattern []byte, lang *Language) (*Query, error) {
	q, qerr := ts.NewQuery(lang, string(pattern))
	if qerr != nil {
		return nil, errors.New(qerr.Error())
	}
	return &Query{inner: q, names: q.CaptureNames()}, nil
}

// Inner 返回底层原生查询对象指针，仅供内部查询执行逻辑使用
func (q *Query) Inner() *ts.Query { return q.inner }

// Close 释放查询对象占用的底层 C 资源
func (q *Query) Close() {
	if q != nil && q.inner != nil {
		q.inner.Close()
		q.inner = nil
	}
}

// CaptureNameForId 根据捕获ID快速获取对应名称
func (q *Query) CaptureNameForId(id uint32) string {
	if int(id) >= len(q.names) {
		return ""
	}
	return q.names[id]
}
