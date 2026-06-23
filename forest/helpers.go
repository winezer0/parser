package forest

//该部分是 forest 通用解析器的辅助定位工具，配合 tags.scm 规则实现代码调用关系归属绑定，
// 核心作用是：识别某一行代码位于哪个函数 / 方法内部，进而把函数调用、符号引用等关联边挂载到对应的外层函数节点上。

import (
	"github.com/winezer0/parser/basetypes"
)

// funcRange 记录单个函数/方法的代码行范围
// 用途：定位函数内部的调用语句，将引用关系归属到其所在的外层函数
type funcRange struct {
	id        string
	startLine int
	endLine   int
}

// buildFuncRanges 遍历已生成的所有节点，提取全部函数、方法的行区间信息
// 实现说明：采用线性遍历，文件内定义节点数量通常仅有数百个，遍历开销很低；
// 后续按行匹配所属函数同样基于该列表线性查找，整体性能可满足常规文件解析需求
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	if result == nil {
		return nil
	}
	var ranges []funcRange
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		// Forest defs that can host a call: anything code-bearing.
		switch n.Kind {
		case basetypes.KindFunction, basetypes.KindMethod:
			ranges = append(ranges, funcRange{
				id: string(n.ID), startLine: n.StartLine, endLine: n.EndLine,
			})
		}
	}
	return ranges
}

// findEnclosingFunc 根据行号查找当前代码所在的**最内层**函数/方法
// 参数：ranges 函数行范围列表，line 待匹配的代码行号（1起始）
// 返回：所属函数节点ID；无匹配则返回空字符串
// 规则：
// 1. 行号不在任意函数区间内 → 返回空
// 2. 存在多层嵌套函数（如闭包、内部函数）→ 优先选择范围最小的内层函数
func findEnclosingFunc(ranges []funcRange, line int) string {
	bestID := ""
	bestSpan := 0
	for _, r := range ranges {
		if line < r.startLine || line > r.endLine {
			continue
		}
		span := r.endLine - r.startLine
		if bestID == "" || span < bestSpan {
			bestID = r.id
			bestSpan = span
		}
	}
	return bestID
}
