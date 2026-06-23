package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	prequery2 "github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// 主入口：extractByTags 基于 SCM 规则解析
// 整体流程（两阶段解析）
// 第一阶段：遍历语法匹配结果
// 识别 @definition.*：调用 emitDefinition 生成代码定义节点，通过 seen 字典全局去重；
// 识别 @reference.call/@reference.function：暂存调用名称 + 行号，不立即生成边。
// 第二阶段：批量处理调用关系
// 调用上一节 buildFuncRanges 收集所有函数行范围；
// 调用 findEnclosingFunc 逐行匹配，确定调用所在的函数 / 文件；
// 自动过滤递归自调用，避免环边；
// 统一生成 EdgeCalls 调用边，目标统一标记为 unresolved::xxx（未做跨文件解析，仅本地引用记录）。
// 兼容设计
// 同时识别 reference.call 和 reference.function，适配不同语言语法库的命名差异，兼容性更强。

// extractByTags 基于语法库内置 tags.scm 规则执行解析
// 作用：将 nvim-treesitter 标准捕获语法，转换为 Gortex 内部图节点、关联边
//
// 遵循行业通用捕获规则（参考 tree-sitter-tags / nvim-treesitter 规范）：
// @definition.xxx   代码定义（函数、方法、类、接口、结构体、枚举、模块、常量、变量、字段、宏、类型、参数）
// @reference.call   函数调用引用
// @reference.implementation 实现引用
// @reference.type   类型引用
// @name             绑定在定义/引用内部的名称节点（提取标识符名称）
//
// 解析分为两个阶段：
//  1. 第一遍遍历：优先解析所有代码定义，生成对应节点并去重
//  2. 第二遍处理调用引用：根据行号匹配调用所在的函数；
//     调用位于模块顶层时，归属到文件根节点
//
// 先产出所有定义、再匹配调用的设计：只需一次遍历收集函数行范围，无需重复解析语法树，提升效率
func (e *Extractor) extractByTags(
	root *sitter.Node, src []byte, filePath string, fileNode *basetypes.Node, result *basetypes.ExtractionResult,
) {
	seen := make(map[string]bool)

	type pendingCall struct {
		name string
		line int
	}
	var calls []pendingCall

	prequery2.EachMatch(e.tagsQ, root, src, func(qr prequery2.QueryResult) {
		var (
			defKind   basetypes.NodeKind
			defNode   *prequery2.CapturedNode
			isRefCall bool
			refLine   int
		)
		nameCap := qr.Captures["name"]

		for capName, captured := range qr.Captures {
			switch {
			case strings.HasPrefix(capName, "definition."):
				if defNode == nil {
					defKind = mapDefinitionKind(capName)
					defNode = captured
				}
			case capName == "reference.call", capName == "reference.function":
				// Two captures cover the same intent across grammars:
				// nvim-treesitter convention is `@reference.call`,
				// but Elm and a few others use `@reference.function`
				// for call-site name references. Treat both as
				// calls; the actual identifier comes from @name.
				isRefCall = true
				refLine = captured.StartLine + 1
			}
		}

		if defNode != nil && defKind != "" && nameCap != nil {
			emitDefinition(filePath, fileNode, e.language, defKind, nameCap, defNode, seen, result)
			return
		}
		if isRefCall && nameCap != nil {
			calls = append(calls, pendingCall{name: strings.TrimSpace(nameCap.Text), line: refLine})
		}
	})

	// member_of 归属处理：根据行号区间匹配方法到所属容器
	buildMemberOfFromRanges(result)

	if len(calls) == 0 {
		return
	}
	ranges := buildFuncRanges(result)
	for _, c := range calls {
		callerID := findEnclosingFunc(ranges, c.line)
		if callerID == "" {
			callerID = string(fileNode.ID)
		}
		// Skip self-edges (e.g. recursive function calling itself).
		if parseNodeName(basetypes.NodeString(callerID)) == c.name {
			continue
		}
		// 启发式过滤：跳过类型签名中的符号引用
		// 特征：调用无外围函数（归属到文件节点）+ 同一文件内存在同名函数定义且行号接近
		if callerID == string(fileNode.ID) && isNearDefinition(c.name, c.line, result) {
			continue
		}
		result.Edges = append(result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.MakeToNodeUNRESOLVED(c.name).ToNodeID(),
			Kind: basetypes.EdgeCalls, SourceFile: filePath, Line: c.line,
		})
	}
}

// buildMemberOfFromRanges 根据行号区间为 tags 路径的成员节点建立 EdgeMemberOf 归属
// 遍历已产出的所有定义节点，对 method/field 类型的成员，查找最近的容器（type/interface/package）建立归属边
// 原理与 findEnclosingFunc 一致：通过行号区间匹配确定嵌套关系
func buildMemberOfFromRanges(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	// 收集容器节点（type/interface/package）的行号区间
	type containerRange struct {
		id        basetypes.NodeString
		startLine int
		endLine   int
	}
	var containers []containerRange
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		switch n.Kind {
		case basetypes.KindType, basetypes.KindInterface, basetypes.KindPackage:
			if n.EndLine >= n.StartLine {
				containers = append(containers, containerRange{
					id: n.ID, startLine: n.StartLine, endLine: n.EndLine,
				})
			}
		}
	}
	if len(containers) == 0 {
		return
	}

	// 为 method/field 查找最近的容器
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		if n.Kind != basetypes.KindMethod && n.Kind != basetypes.KindField {
			continue
		}
		// 选择行号区间包含该成员的最内层容器
		var best *basetypes.NodeString
		bestSpan := 0
		for _, c := range containers {
			if n.StartLine >= c.startLine && n.EndLine <= c.endLine {
				span := c.endLine - c.startLine
				if best == nil || span < bestSpan {
					best = &c.id
					bestSpan = span
				}
			}
		}
		// 如果成员在文件级（无容器），则跳过
		if best == nil {
			continue
		}
		result.Edges = append(result.Edges, &basetypes.Edge{
			From: n.ID, To: *best,
			Kind: basetypes.EdgeMemberOf, SourceFile: n.FilePath,
			Line: n.StartLine,
		})
	}
}

// parseNodeName 从统一格式节点 ID 中提取符号名称
// 统一格式示例：NODE::[function]::[add]::[foo.rs]::[10]::[0]
func parseNodeName(id basetypes.NodeString) string {
	tn := basetypes.ParseToNode(id)
	return tn.Name
}

// isNearDefinition 检查调用点是否在符号定义附近（行号差 ≤1）
// 用于 tags 路径过滤类型签名中的符号引用（特征：引用行与定义行紧邻）
func isNearDefinition(name string, callLine int, result *basetypes.ExtractionResult) bool {
	for _, n := range result.Nodes {
		if n.Name == name {
			diff := n.StartLine - callLine
			if diff < 0 {
				diff = -diff
			}
			if diff <= 1 {
				return true
			}
		}
	}
	return false
}

// mapDefinitionKind
// 将 nvim-treesitter 标准定义标识 映射为 Gortex 内部统一的图节点类型
// 未知类型默认降级为普通函数类型（最通用的符号类型）
func mapDefinitionKind(capName string) basetypes.NodeKind {
	switch strings.TrimPrefix(capName, "definition.") {
	case "function", "macro":
		return basetypes.KindFunction
	case "method":
		return basetypes.KindMethod
	case "class", "struct", "union", "enum", "type":
		return basetypes.KindType
	case "interface", "trait":
		return basetypes.KindInterface
	case "constant":
		return basetypes.KindConstant
	case "variable":
		return basetypes.KindVariable
	case "field":
		return basetypes.KindField
	case "module", "namespace":
		return basetypes.KindPackage
	case "parameter":
		// 仅做粗粒度签名解析，跳过函数参数（避免节点数量爆炸）
		return ""
	default:
		return basetypes.KindFunction
	}
}

// emitDefinition 通用定义节点生成函数
// 同时被 tags.scm 解析、纯遍历解析共用
// 能力：过滤空名称、节点去重、生成符号节点 + 文件→符号的定义边
func emitDefinition(
	filePath string,
	fileNode *basetypes.Node,
	language string,
	kind basetypes.NodeKind,
	nameCap *prequery2.CapturedNode,
	bodyCap *prequery2.CapturedNode,
	seen map[string]bool,
	result *basetypes.ExtractionResult,
) {
	name := strings.TrimSpace(nameCap.Text)
	if name == "" || kind == "" {
		return
	}

	startLine := bodyCap.StartLine + 1
	endLine := bodyCap.EndLine + 1
	if startLine == 0 {
		startLine = nameCap.StartLine + 1
	}
	if endLine == 0 {
		endLine = nameCap.EndLine + 1
	}

	id := basetypes.BuildNodeID(filePath, startLine, 0, kind, name)
	if seen[string(id)] {
		return
	}
	seen[string(id)] = true

	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: id, Kind: kind, Name: name,
		FilePath: filePath, StartLine: startLine, EndLine: endLine,
		Language: language,
	})
	result.Edges = append(result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(fileNode.ID), To: id, Kind: basetypes.EdgeDefines,
		SourceFile: filePath, Line: startLine,
	})
}
