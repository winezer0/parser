package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyAsyncSpawns 检测函数体中的 await 和 asyncio 调用，生成 EdgeSpawns 边
func (h *PyHandler) emitPyAsyncSpawns(
	ownerID string, body *sitter.Node, src []byte,
	filePath string, result *basetypes.ExtractionResult,
) {
	if body == nil {
		return
	}
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n == nil {
			return true
		}
		switch n.Type() {
		case "await":
			// await expr — 提取被 await 的调用目标
			for i := 0; i < int(n.NamedChildCount()); i++ {
				child := n.NamedChild(i)
				if child == nil {
					continue
				}
				target := pyCallTargetName(child, src)
				if target == "" {
					target = child.Content(src)
				}
				if target == "" {
					continue
				}
				line := int(n.StartPoint().Row) + 1
				toNode := basetypes.ToNode{
					NodeKind: basetypes.KindType, Name: target,
					Language: basetypes.LanguagePython, IsResolved: false,
				}
				edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeSpawns, filePath, line)
				edge.Source = basetypes.SourceUnknown
				edge.Origin = basetypes.OriginASTInferred
				edge.Meta = map[string]any{basetypes.MetaMode: "async", basetypes.MetaTarget: target}
				result.AddEdge(edge)
			}
			return false // 不深入 await 的子节点
		case "call":
			// asyncio.gather / asyncio.create_task / asyncio.ensure_future / asyncio.run
			if isAsyncioCall(n, src) {
				target := pyCallTargetName(n, src)
				if target != "" {
					line := int(n.StartPoint().Row) + 1
					toNode := basetypes.ToNode{
						NodeKind: basetypes.KindType, Name: target,
						Language: basetypes.LanguagePython, IsResolved: false,
					}
					edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeSpawns, filePath, line)
					edge.Source = basetypes.SourceUnknown
					edge.Origin = basetypes.OriginASTInferred
					edge.Meta = map[string]any{basetypes.MetaMode: "async", basetypes.MetaTarget: target}
					result.AddEdge(edge)
				}
			}
			return true
		case "function_definition", "class_definition", "lambda":
			return false // 不进入嵌套函数/类/lambda
		}
		return true
	})
}

// isAsyncioCall 判断调用是否为 asyncio.* 方法
func isAsyncioCall(callNode *sitter.Node, src []byte) bool {
	if callNode == nil {
		return false
	}
	fn := callNode.ChildByFieldName("function")
	if fn == nil || fn.Type() != "attribute" {
		return false
	}
	obj := fn.ChildByFieldName("object")
	if obj == nil || obj.Type() != "identifier" {
		return false
	}
	return obj.Content(src) == "asyncio"
}

// pyCallTargetName 从调用节点中提取可调用目标名称
func pyCallTargetName(n *sitter.Node, src []byte) string {
	if n == nil {
		return ""
	}
	switch n.Type() {
	case "call":
		fn := n.ChildByFieldName("function")
		if fn != nil {
			return pyCallTargetName(fn, src)
		}
	case "identifier":
		return n.Content(src)
	case basetypes.MetaAttribute:
		return n.Content(src)
	}
	return ""
}

// walkPyNodes 通用前序遍历，返回 false 停止深入
func walkPyNodes(n *sitter.Node, visit func(*sitter.Node) bool) {
	if n == nil {
		return
	}
	if !visit(n) {
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		walkPyNodes(n.NamedChild(i), visit)
	}
}

// pyResolveUnionType 拆分联合类型（PEP-604），如 User | None -> ["User", "None"]
func pyResolveUnionType(raw string) []string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	// 括号感知拆分
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '|':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(s[start:]))
	// 过滤空串
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// canonicalizePyTypeRef 规范化 Python 类型引用
// 处理 Optional[X] -> X, List[X] -> X, X | None -> X, 模块前缀 -> 短名
func canonicalizePyTypeRef(t string) string {
	s := strings.TrimSpace(t)
	if s == "" {
		return ""
	}
	// 去除 Optional[...]
	if strings.HasPrefix(s, "Optional[") && strings.HasSuffix(s, "]") {
		s = s[len("Optional[") : len(s)-1]
	}
	// 去除 Union[...] 中的 None
	if strings.HasPrefix(s, "Union[") && strings.HasSuffix(s, "]") {
		s = s[len("Union[") : len(s)-1]
		// 取第一个非 None 类型
		for _, part := range pyResolveUnionType(s) {
			if part != "None" {
				s = part
				break
			}
		}
	}
	// PEP-604: X | None -> X
	if parts := pyResolveUnionType(s); len(parts) > 1 {
		for _, p := range parts {
			if p != "None" {
				s = p
				break
			}
		}
	}
	// 去除泛型参数 Foo[T] -> Foo
	if i := strings.IndexByte(s, '['); i > 0 {
		s = s[:i]
	}
	// 去除模块前缀 pkg.Foo -> Foo
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		s = s[i+1:]
	}
	// 去除括号
	s = strings.Trim(s, "()")
	return strings.TrimSpace(s)
}

// isPyPrimitive 判断类型名是否为 Python 原始类型（用于返回值过滤）
func isPyPrimitive(t string) bool {
	primitives := map[string]bool{
		"": true, "None": true, "Any": true, "Never": true,
		"object": true, "str": true, "int": true, "float": true,
		"bool": true, "bytes": true, "bytearray": true, "complex": true,
	}
	return primitives[t]
}
