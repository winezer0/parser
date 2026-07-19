package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractByWalker 当语法库未提供 tags.scm 查询脚本时的降级解析方案
// 原理：递归遍历语法树中所有具名节点，通过**节点名称前缀/后缀规则**做启发式匹配
// 适配 Tree-sitter 社区通用命名规范：
// 节点名以 _definition / _declaration / _specifier 结尾，代表各类代码定义节点
//
// 设计思路：采用简易通用逻辑，专门服务于大量无专属查询脚本的长尾语法（约440种）
// 无需为每种语言单独编写查询规则，即可完成基础代码签名提取；
// 若该启发式规则识别效果不佳，可上游补充 tags.scm 脚本，或在内部目录为该语言单独实现定制解析器
func (e *Extractor) extractByWalker(
	root *sitter.Node, src []byte, em *basetypes.NodeEmitter,
) {
	var containerStack []string
	var funcStack []string

	var walk func(n *sitter.Node, parentType string)
	walk = func(n *sitter.Node, parentType string) {
		if n == nil {
			return
		}

		nodeType := n.Type()

		// 第一优先级：调用表达式检测（必须在 classifyKind 之前，防止 method_invocation 等被误分类为定义）
		if isCallLikeNode(nodeType) {
			if callName := extractCallName(n, src); callName != "" {
				callerID := em.FileID
				if len(funcStack) > 0 {
					callerID = funcStack[len(funcStack)-1]
				}
				// 跳过自调用（递归）
				if parseNodeName(callerID) != callName {
					em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callName, IsResolved: false}, Kind: basetypes.EdgeCalls, Line: int(n.StartPoint().Row) + 1}))
				}
			}
			// 不 return：继续递归子节点以捕获嵌套调用
		} else if kind := classifyKind(e.language, nodeType); kind != "" {
			// Import 节点由 extractImports 统一处理（在 Extract() 中执行）
			if kind == basetypes.KindImport {
				return
			}

			// Haskell 类型构造器过滤：  //TODO 此处代码结构不够优雅，
			// tree-sitter-haskell 中 _qtype_function（类型级函数应用）与 function（函数定义）
			// 共享 node type 名称 "function"。当 "function" 节点位于 signature（类型签名）
			// 内部时，表示该节点是类型构造器（如 Int、Maybe），而非真正的函数定义。
			// 跳过这些误识别节点，避免类型名被错误归类为 KindFunction。
			if e.language == "haskell" && kind == basetypes.KindFunction {
				if parentType == "signature" || strings.HasPrefix(parentType, "type_") {
					goto walkChildren
				}
			}

			if name := nodeName(n, src); name != "" {
				// 提取节点 value 字段（如 dotenv 变量赋值 = 右侧值）
				var meta map[string]any
				if val := extractNodeField(n, "value", src); val != "" {
					meta = map[string]any{basetypes.MetaValue: val}
				} else if e.language == "dotenv" { //TODO 此处代码结构不够优雅，
					// dotenv 兜底：tree-sitter-dotenv 语法无 field("value") 时，
					// 从节点源码 KEY=VALUE 中直接提取 = 右侧值
					if text := n.Content(src); len(text) > 0 {
						if idx := strings.IndexByte(text, '='); idx >= 0 && idx+1 < len(text) {
							meta = map[string]any{basetypes.MetaValue: strings.TrimSpace(text[idx+1:])}
						}
					}
				}

				// gotmpl 模板字段引用处理： //TODO 此处代码结构不够优雅，
				// {{.FieldName}} 是字段引用，非字段定义。跳过定义节点发射，
				// 改为生成 references 边引用到 define 块中已有的字段声明。
				if e.language == "gotmpl" && kind == basetypes.KindField {
					em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}, Kind: basetypes.EdgeReferences, Line: int(n.StartPoint().Row) + 1}))
					goto walkChildren
				}

				id := e.emitWalkerNode(em, kind, name, n, meta)
				if id == "" {
					return
				}
				// 维护函数栈，用于将调用归属到当前函数
				if isFuncKindWalker(kind) {
					funcStack = append(funcStack, id)
					defer func() { funcStack = funcStack[:len(funcStack)-1] }()
				}
				// 维护容器栈（class/struct/interface），用于生成 EdgeMemberOf 归属边
				if isContainerKindWalker(kind) {
					containerStack = append(containerStack, id)
					defer func() { containerStack = containerStack[:len(containerStack)-1] }()
				} else if len(containerStack) > 0 && isMemberKindWalker(kind) {
					em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: id, To: basetypes.ToNode{ID: containerStack[len(containerStack)-1], IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(n.StartPoint().Row) + 1}))
				}
			}
		}

	walkChildren:
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), nodeType)
		}
	}
	walk(root, "")
}

// extractNodeField 提取 named node 的指定 field 子节点的文本内容
// 适用于 tree-sitter 的 field("xxx", ...) 语法定义
// （例如 dotenv 的 field("value", $.value) 或 field("name", $.identifier)）
// 无匹配时返回空字符串
func extractNodeField(n *sitter.Node, fieldName string, src []byte) string {
	if child := n.ChildByFieldName(fieldName); child != nil {
		return strings.TrimSpace(child.Content(src))
	}
	return ""
}

// isCallLikeNode 判断节点类型是否为调用表达式
// 覆盖 Tree-sitter 生态中通用的调用节点命名模式
// 必须在 classifyKind 之前检查，防止 method_invocation/function_call 被误分类为定义
func isCallLikeNode(typeName string) bool {
	lower := strings.ToLower(typeName)
	switch {
	case strings.Contains(lower, "call_expression"),
		strings.Contains(lower, "method_invocation"),
		strings.Contains(lower, "function_call"),
		strings.Contains(lower, "emit_statement"):
		return true
	case lower == "apply" || lower == "application":
		return true
	}
	return false
}

// extractCallName 从调用表达式节点提取被调用目标名称
// 优先使用 function 字段（标准 call_expression 结构），兜底取第一个命名子节点
// 对 Solidity emit_statement，从子 call_expression 的 function 字段提取事件名
func extractCallName(n *sitter.Node, src []byte) string {
	// Solidity emit_statement: 从子节点 call_expression 中提取 function
	if strings.Contains(strings.ToLower(n.Type()), "emit_statement") && n.NamedChildCount() > 0 {
		if callExpr := n.NamedChild(0); callExpr != nil {
			if fn := callExpr.ChildByFieldName("function"); fn != nil {
				return strings.TrimSpace(fn.Content(src))
			}
		}
	}
	if fn := n.ChildByFieldName("function"); fn != nil {
		return strings.TrimSpace(fn.Content(src))
	}
	if n.NamedChildCount() > 0 {
		if c := n.NamedChild(0); c != nil {
			return strings.TrimSpace(c.Content(src))
		}
	}
	return ""
}

// isContainerKindWalker 判断节点类型是否为可包含成员的容器
// 容器类型包括：类型（class/struct/enum/union）、接口、包/模块
func isContainerKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindType || kind == basetypes.KindInterface || kind == basetypes.KindPackage
}

// isMemberKindWalker 判断节点类型是否为可归属于容器的成员
// 成员类型包括：方法、字段
func isMemberKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindMethod || kind == basetypes.KindField
}

// isFuncKindWalker 判断节点类型是否为函数/方法定义
// 用于函数调用归属追踪
func isFuncKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindFunction || kind == basetypes.KindMethod
}

// extractImportPathWalker 从导入声明节点中提取导入路径
// 在子节点中查找字符串字面量或标识符作为路径
func extractImportPathWalker(n *sitter.Node, src []byte) string {
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		typ := c.Type()
		if strings.Contains(typ, "string") ||
			strings.Contains(typ, "path") ||
			strings.Contains(typ, "module") ||
			strings.Contains(typ, "identifier") ||
			strings.Contains(typ, "name") {
			return strings.TrimSpace(c.Content(src))
		}
	}
	// 兜底：从节点全文提取 import/use/include 后的路径
	// 适用场景：导入路径为匿名节点（如 Solidity string_literal）
	text := strings.TrimSpace(n.Content(src))
	for _, kw := range []string{"import", "use", "include"} {
		if idx := strings.Index(text, kw); idx >= 0 {
			after := strings.TrimSpace(text[idx+len(kw):])
			if after != "" {
				end := strings.IndexAny(after, " \n\r\t;")
				if end < 0 {
					end = len(after)
				}
				path := strings.Trim(strings.TrimSpace(after[:end]), "\";'")
				if path != "" {
					return path
				}
			}
		}
	}
	return ""
}

// emitImportEdgeWalker 生成导入节点及对应的 EdgeImports + EdgeContains 边
func emitImportEdgeWalker(em *basetypes.NodeEmitter, importPath string, n *sitter.Node) {
	startLine := int(n.StartPoint().Row) + 1
	endLine := int(n.EndPoint().Row) + 1

	id := em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindImport, Name: importPath, StartLine: startLine, StartCol: 0, EndLine: endLine, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeImports, Line: startLine}))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeContains, Line: startLine}))
}

// emitWalkerNode 是适配语法树遍历模式的节点生成方法
// 功能与 emitDefinition 保持一致，区别在于：
// 该方法直接使用原生 sitter.Node 获取位置信息，而非查询捕获节点 CapturedNode
// 返回生成的节点 ID；节点被去重时返回空字符串
func (e *Extractor) emitWalkerNode(
	em *basetypes.NodeEmitter, kind basetypes.NodeKind, name string,
	n *sitter.Node, meta map[string]any,
) string {
	startLine := int(n.StartPoint().Row) + 1
	endLine := int(n.EndPoint().Row) + 1

	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}

	nodeAuto249 := em.Node(basetypes.NodeSpec{Kind: kind, Name: name, StartLine: startLine, StartCol: 0, EndLine: endLine, EndCol: 0, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto249)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto249.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	return nodeAuto249.ID
}

// classifyKind 将 Tree-sitter 原生节点类型名，映射为系统标准图节点类型 graph.NodeKind
// 映射逻辑分为两层优先级处理：
//
//  1. 语言专属映射（优先级最高）
//     通过 languageKindMap[语言名][节点类型名] 实现单独适配，专门处理命名不通用的语法库：
//     例：Erlang 使用 fun_decl / function_clause、Haskell 使用 function / signature、
//     Crystal 使用 class_def / method_def 等非标准后缀命名。
//     这类特殊映射通过 dump_kinds_test 工具提前分析语法规则并配置。
//
//  2. 通用后缀匹配（兜底方案）
//     面向绝大多数遵循社区通用命名规范的长尾语法库，
//     匹配 *_definition、*_declaration、*_specifier 这类标准后缀。
//
// 后缀匹配注意顺序：**长规则/更具体的规则优先判断**
// 例如优先匹配 function_declaration，再通用匹配 _declaration，避免短规则误拦截长规则。
