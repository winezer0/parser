package prequery

import (
	"fmt"

	"github.com/winezer0/parser/tsitter"
)

// PreparedQuery 预编译的 tree-sitter 查询对象，可在多次解析调用中重复使用
// 建议在提取器初始化阶段一次性编译并长期持有。
// 该查询对象只读场景下线程安全，能避免大规模仓库索引时，每次调用都执行 CGO 编译带来的性能损耗。
type PreparedQuery struct {
	q *tsitter.Query
	// names 缓存映射：将捕获项索引对应到名称，编译阶段一次性生成
	// 原生 ts.Query.CaptureNameForId 会跨 CGO 调用，且每次都会新建字符串；
	// 单个文件内查询会触发成千上万次调用，会产生大量内存分配，因此提前缓存优化性能。
	names []string
}

// CapturedNode 存储单个被捕获的 tree-sitter 语法节点信息
type CapturedNode struct {
	Text      string        // 节点对应的原始文本内容
	StartLine int           // 起始行号，tree-sitter 原生规则：从 0 开始计数
	EndLine   int           // 结束行号，从 0 开始计数
	StartCol  int           // 起始列号
	EndCol    int           // 结束列号
	Node      *tsitter.Node // 指向原始 tree-sitter 节点对象
}

// NodeText 从源码字节数据中提取 tree-sitter 节点对应的文本内容
func NodeText(node *tsitter.Node, src []byte) string {
	return node.Content(src)
}

// QueryResult 表示 tree-sitter 查询命中的单条匹配结果
type QueryResult struct {
	Captures map[string]*CapturedNode // 捕获项集合：key为捕获名称，value为对应捕获的语法节点信息
}

// NewPreparedQuery 根据指定语言编译 tree-sitter 查询规则
// 返回的 PreparedQuery 可配合池化查询游标，在多个协程中并发安全使用
func NewPreparedQuery(pattern string, lang *tsitter.Language) (*PreparedQuery, error) {
	q, err := tsitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter query compile: %w", err)
	}
	// 编译查询并提前缓存所有捕获项名称，优化后续查询性能
	return &PreparedQuery{q: q, names: q.Inner().CaptureNames()}, nil
}

// MustPreparedQuery 是 NewPreparedQuery 的断言版本
// 编译出错时直接触发 panic 终止程序。
// 适用于提取器内部硬编码的固定查询规则：这类内容属于代码常量，
// 编译失败代表提取器本身存在缺陷，而非运行时数据问题，因此在初始化阶段直接报错退出。
func MustPreparedQuery(pattern string, lang *tsitter.Language) *PreparedQuery {
	q, err := NewPreparedQuery(pattern, lang)
	if err != nil {
		panic(err)
	}
	return q
}

// captureName 根据捕获项索引获取对应的名称
// 优先从本地缓存切片中读取；仅当索引超出缓存范围（如未正常生成缓存的查询实例）时，才降级调用原生CGO接口获取
func (pq *PreparedQuery) captureName(id uint32) string {
	if int(id) < len(pq.names) {
		return pq.names[id]
	}
	return pq.q.CaptureNameForId(id)
}

// Close releases the underlying query. After Close the PreparedQuery
// must not be used.
func (pq *PreparedQuery) Close() {
	if pq != nil && pq.q != nil {
		pq.q.Close()
		pq.q = nil
	}
}

// runQuery 核心查询迭代逻辑（高频执行路径）
// 驱动查询游标完成遍历，在游标迭代前先拷贝捕获节点数据（避免复用缓冲区导致数据被覆盖）
// 最终组装为提取器所需的标准化查询结果集
func runQuery(pq *PreparedQuery, node *tsitter.Node, src []byte) []QueryResult {
	if node == nil || node.Inner() == nil {
		return nil
	}
	cursor := getCursor()
	defer putCursor(cursor)

	iter := cursor.Matches(pq.q.Inner(), node.Inner(), src)
	var results []QueryResult
	for {
		match := iter.Next()
		if match == nil {
			break
		}
		if len(match.Captures) == 0 {
			continue
		}
		qr := QueryResult{Captures: make(map[string]*CapturedNode, len(match.Captures))}
		for _, c := range match.Captures {
			// c.Node is a value; copying it detaches from the cursor's
			// per-match buffer so the pointer stays valid after Next().
			// c.Node 属于值类型，进行拷贝操作后会与游标内部单次匹配缓冲区解除绑定
			// 确保游标执行 Next() 切换下一条结果后，当前节点指针依然有效可用
			nodeCopy := c.Node
			name := pq.captureName(c.Index)
			sp := nodeCopy.StartPosition()
			ep := nodeCopy.EndPosition()
			qr.Captures[name] = &CapturedNode{
				Text:      nodeCopy.Utf8Text(src),
				StartLine: int(sp.Row),
				EndLine:   int(ep.Row),
				StartCol:  int(sp.Column),
				EndCol:    int(ep.Column),
				Node:      node.WrapVal(nodeCopy),
			}
		}
		results = append(results, qr)
	}
	return results
}

// RunQuery 执行 tree-sitter S 表达式查询，针对指定语法节点进行匹配并返回所有结果及捕获内容
// 注意：该方法每次调用都会重新编译查询规则。高频调用场景请改用 RunPrepared + 预编译查询对象，提升性能
func RunQuery(pattern string, lang *tsitter.Language, node *tsitter.Node, src []byte) ([]QueryResult, error) {
	q, err := tsitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter query compile: %w", err)
	}
	defer q.Close()
	// 封装为预编译查询结构，统一调用底层查询逻辑
	return runQuery(&PreparedQuery{q: q, names: q.Inner().CaptureNames()}, node, src), nil
}

// RunPrepared 基于预编译查询对象执行语法节点匹配查询，返回所有匹配结果及捕获内容
func RunPrepared(pq *PreparedQuery, node *tsitter.Node, src []byte) []QueryResult {
	if pq == nil || pq.q == nil {
		return nil
	}
	return runQuery(pq, node, src)
}
