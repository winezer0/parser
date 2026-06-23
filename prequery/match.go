package prequery

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// matchScratch 临时复用容器
// 用于承载 EachMatch 单次调用过程中，捕获结果映射表与节点数据切片。
// 通过对象池全局复用，减少频繁创建 map 和切片带来的堆内存分配，
// 优化高频查询场景下的内存抖动问题。
type matchScratch struct {
	captures map[string]*CapturedNode
	nodes    []CapturedNode
}

// EachMatch
// 备注：此前曾尝试在 EachMatch 内部增加字符串驻留表，用来对重复标识符（如内核 C 代码里的 kmalloc、printk 等）
// 做文本去重，减少 Utf8Text 重复拷贝的开销。
// 但该方案在 linux/drivers 驱动目录实测后，**整体运行耗时反而增加了 11–13 秒**：
// 单纯对象池基准耗时 51.4 秒；驻留表采用归还时清空模式耗时 62.6 秒；采用保留数据模式耗时 64.6 秒。
// 原因分析：标识符重复度并不高（大部分捕获内容都是文件内独有的函数、变量名，并非少量高频公共函数），
// 字符串去重的映射表操作开销，已经超过了减少内存分配带来的收益。
// 若跨调用保留驻留表，映射表会持续膨胀，进一步拖慢查询查找效率。
// 结论：当前直接拷贝 Utf8Text 文本的方案表现稳定，继续沿用现有对象池方案，不再启用字符串驻留优化。

// EachMatch 执行预编译查询，并对每一条匹配结果依次回调执行自定义逻辑
//
// 【高频路径使用约定】
// 单次 EachMatch 调用过程中，返回的 QueryResult.Captures 映射、以及内部 *CapturedNode 对象
// 均为**复用内存**，本轮调用结束后会统一归还至对象池。
// 调用方必须在回调函数 fn 内**同步处理当前结果**，禁止将 Captures 或 *CapturedNode 引用
// 保留到下一轮匹配迭代中——底层内存会被原地覆盖重写。
// 如需延后处理数据，请自行把文本、行号、原始节点等字段拷贝到调用方独立结构体中。
//
// 优化目的：该机制彻底消除每轮匹配时重复创建 map、实例化 CapturedNode 带来的堆内存分配，
// 大幅降低大型仓库索引场景下的内存抖动；在 35000 个文件的 Linux 驱动目录索引场景中，
// 优化前累计内存分配曾高达 5.5GB，池化复用后可显著改善该问题。
func EachMatch(pq *PreparedQuery, node *sitter.Node, src []byte, fn func(QueryResult)) {
	if pq == nil || pq.q == nil {
		return
	}
	if node == nil || node.Inner() == nil {
		return
	}
	cursor := getCursor()
	defer putCursor(cursor)

	scratch := getMatchScratch()
	defer putMatchScratch(scratch)

	iter := cursor.Matches(pq.q.Inner(), node.Inner(), src)
	for {
		match := iter.Next()
		if match == nil {
			break
		}
		if len(match.Captures) == 0 {
			continue
		}

		// 原地清空当前匹配结果容器：映射表与节点切片内存复用
		// clear 清空原有数据，复杂度为线性，但捕获项数量通常极少（一般少于8个），开销可忽略
		clear(scratch.captures)
		if cap(scratch.nodes) < len(match.Captures) {
			scratch.nodes = make([]CapturedNode, len(match.Captures))
		} else {
			scratch.nodes = scratch.nodes[:len(match.Captures)]
		}

		for i, c := range match.Captures {
			nodeCopy := c.Node
			name := pq.captureName(c.Index)
			sp := nodeCopy.StartPosition()
			ep := nodeCopy.EndPosition()
			scratch.nodes[i] = CapturedNode{
				Text:      nodeCopy.Utf8Text(src),
				StartLine: int(sp.Row),
				EndLine:   int(ep.Row),
				StartCol:  int(sp.Column),
				EndCol:    int(ep.Column),
				Node:      node.WrapVal(nodeCopy),
			}
			scratch.captures[name] = &scratch.nodes[i]
		}
		fn(QueryResult{Captures: scratch.captures})
	}
}
