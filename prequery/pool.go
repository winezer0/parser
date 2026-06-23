package prequery

import (
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/parser/tsitter"
)

// parserPool 解析器对象池，用于在多次 ParseFile 调用间复用 *sitter.Parser 实例
// 作用：让每个索引工作线程只需一次性分配解析器，避免每处理一个文件都反复创建、释放底层 C 语言 TSParser 实例，降低开销。
//
// 池化规则：仅缓存**上一次解析执行成功**的解析器。
// 原理说明：若解析过程在 tree-sitter 语法树平衡阶段被取消，会导致底层 C 解析器内部
// canceled_balancing 标记位被置位；调用 ts_parser_reset 无法清除该标记。
// 若继续复用该解析器执行 ts_parser_parse，会直接触发分支跳转并因断言失败终止流程。
// 因此规定：解析返回错误时，直接关闭该解析器、不再放回对象池；仅靠 Reset() 无法修复异常解析器。
var parserPool = sync.Pool{
	New: func() any { return tsitter.NewParser() },
}

// getParser 从对象池中获取解析器实例，并为其绑定指定语言
func getParser(lang *tsitter.Language) *tsitter.Parser {
	p := parserPool.Get().(*tsitter.Parser)
	p.SetLanguage(lang)
	return p
}

// putParser 解析成功后将解析器归还至对象池
// 调用 Reset 清空已解析语法树、旧树等引用，避免池内解析器长期持有内存造成泄漏。
// 注意：仅解析正常完成时才可调用本方法。
// 若解析过程报错，切勿复用该解析器：底层 C 解析器的 canceled_balancing 标记无法通过 Reset 清除，
// 因此解析失败的解析器会直接执行关闭操作，而非放回池中。
func putParser(p *tsitter.Parser) {
	if p == nil {
		return
	}
	p.Reset()
	parserPool.Put(p)
}

// cursorPool 查询游标对象池，用于在多次查询执行过程中复用 ts.QueryCursor 实例
// 该游标在每次执行 Matches() 匹配时均为无状态、全新迭代，因此对象池复用是安全的
var cursorPool = sync.Pool{
	New: func() any { return ts.NewQueryCursor() },
}

func getCursor() *ts.QueryCursor { return cursorPool.Get().(*ts.QueryCursor) }

func putCursor(c *ts.QueryCursor) { cursorPool.Put(c) }

var matchScratchPool = sync.Pool{
	New: func() any {
		return &matchScratch{
			captures: make(map[string]*CapturedNode, 8),
			nodes:    make([]CapturedNode, 0, 8),
		}
	},
}

func getMatchScratch() *matchScratch {
	return matchScratchPool.Get().(*matchScratch)
}

func putMatchScratch(s *matchScratch) {
	if s == nil {
		return
	}
	// 控制切片容量，避免极端场景造成内存常驻
	// 防止个别特殊文件（例如自动生成、包含五万条匹配的头文件）
	// 产生超大缓冲区，并在后续整个运行周期内一直占用内存。
	// 常规内核 C 代码的捕获数量一般不超过 256，超出该容量则重置为小容量切片，下次使用重新分配
	if cap(s.nodes) > 256 {
		s.nodes = make([]CapturedNode, 0, 8)
	}
	clear(s.captures)
	matchScratchPool.Put(s)
}
