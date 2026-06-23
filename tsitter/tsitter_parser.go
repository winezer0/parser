package tsitter

import (
	"context"
	"errors"
	"fmt"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Parser 解析器封装类型
// 在原生 *ts.Parser 基础上扩展实现带上下文取消功能的 ParseCtx 方法
// 借助新版 API 的进度回调机制响应上下文终止信号
type Parser struct {
	inner *ts.Parser
}

// NewParser 创建全新解析器实例，调用方使用完毕必须手动调用 Close 释放资源
func NewParser() *Parser { return &Parser{inner: ts.NewParser()} }

// Close 释放解析器占用的底层 C 资源
func (p *Parser) Close() {
	if p != nil && p.inner != nil {
		p.inner.Close()
		p.inner = nil
	}
}

// SetLanguage 为解析器绑定指定语言语法库
// 为兼容旧版无返回值风格，内部忽略底层返回的错误（如ABI版本不兼容）
// 工程前提：项目在编译阶段已保证语法库与解析器版本匹配
func (p *Parser) SetLanguage(lang *Language) { _ = p.inner.SetLanguage(lang) }

// Reset 清空解析器内部缓存状态：已生成语法树、旧语法树引用、解析栈、临时令牌等
// 可将正常解析完成的解析器复用至其他文档；该方法**不会清空已绑定的编程语言**
//
// 重要注意：
// 若解析过程被主动取消，请勿调用 Reset 复用该解析器
// 底层 ts_parser_reset 不会清除 C 解析器内部的 canceled_balancing 标记，
// 会导致解析器永久异常：下次解析会直接触发内部断言、强制终止流程。
// 凡是解析被取消/异常中断的解析器，请直接调用 Close 销毁，禁止重置复用。
// 参考实现：parser.ParseFile
func (p *Parser) Reset() {
	if p != nil && p.inner != nil {
		p.inner.Reset()
	}
}

// ParseCtx 结合上下文完成源码解析，支持超时、取消等终止控制
// 返回生成的语法树实例，调用方使用后必须手动调用 Close 释放资源
// 实现原理：通过进度回调轮询上下文状态判断是否终止解析
// 说明：解析中断无法做到精确到单个字节，回调触发时机由 Tree-sitter 内部调度决定
func (p *Parser) ParseCtx(ctx context.Context, old *Tree, src []byte) (*Tree, error) {
	var oldTree *ts.Tree
	if old != nil {
		oldTree = old.inner
	}
	cancelled := false
	opts := &ts.ParseOptions{
		ProgressCallback: func(_ ts.ParseState) bool {
			if ctx.Err() != nil {
				cancelled = true
				return true // true aborts the parse
			}
			return false
		},
	}
	tree := p.inner.ParseWithOptions(func(offset int, _ ts.Point) []byte {
		if offset >= len(src) {
			return nil
		}
		return src[offset:]
	}, oldTree, opts)
	if tree == nil {
		if cancelled {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return nil, errors.New("tree-sitter: parse cancelled")
		}
		return nil, fmt.Errorf("tree-sitter: parse returned nil")
	}
	return &Tree{inner: tree}, nil
}
