package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// normalizeKotlinTypeName 规范化 Kotlin 类型名称。
func normalizeKotlinTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "val ")
	s = strings.TrimPrefix(s, "var ")
	if i := strings.Index(s, "<"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSpace(s)
}

func resolveKotlinTypeName(raw string, aliases kotlinAliasMap) string {
	name := normalizeKotlinTypeName(raw)
	if name == "" {
		return ""
	}
	if aliases != nil {
		if resolved := aliases[name]; resolved != "" {
			return resolved
		}
	}
	return name
}

func kotlinReceiverRootType(receiver string, aliases kotlinAliasMap) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return resolveKotlinTypeName(receiver, aliases)
}

func kotlinArgCountByName(result *basetypes.ExtractionResult, callerID string, name string) *int {
	for _, node := range result.Nodes {
		if node.Name != name {
			continue
		}
		if node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod {
			continue
		}
		return node.ArgCount
	}
	return nil
}

// buildFuncRanges 构建函数行范围列表，委托给 langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc 查找包含给定行号的函数，委托给 langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}

// funcRange 函数行范围，使用 langutils.FuncRange 统一实现
type funcRange = langutils.FuncRange

// findEnclosingKotlinContainer 查找函数所在的类、object 或 companion object 容器。
func findEnclosingKotlinContainer(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "class_declaration", "object_declaration", "companion_object":
			return current
		}
	}
	return nil
}

// kotlinContainerName 读取类或 object 容器名称。
func kotlinContainerName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if kotlinIsCompanionObject(node, src) {
		if owner := findEnclosingKotlinTypeOwner(node); owner != nil {
			return kotlinContainerName(owner, src)
		}
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier", "simple_identifier":
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

func findEnclosingKotlinTypeOwner(node *sitter.Node) *sitter.Node {
	for current := node.Parent(); current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" {
			return current
		}
	}
	return nil
}

func kotlinObjectName(node *sitter.Node, src []byte) string {
	if node == nil || (node.Type() != "object_declaration" && node.Type() != "companion_object") {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimPrefix(text, "companion object")
	text = strings.TrimPrefix(text, "object")
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	for _, sep := range []string{"{", ":", "\n"} {
		if idx := strings.Index(text, sep); idx >= 0 {
			text = text[:idx]
		}
	}
	return strings.TrimSpace(text)
}

func kotlinIsCompanionObject(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	if node.Type() == "companion_object" {
		return true
	}
	if node.Type() != "object_declaration" {
		return false
	}
	return strings.Contains(node.Content(src), "companion object")
}

// kotlinNodeHasChildType 判断节点是否包含某种直接子节点类型。
func kotlinNodeHasChildType(node *sitter.Node, typ string) bool {
	if node == nil {
		return false
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return true
		}
	}
	return false
}

// kotlinFindChild 查找第一个匹配类型的直接子节点。
func kotlinFindChild(node *sitter.Node, typ string) *sitter.Node {
	if node == nil {
		return nil
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return child
		}
	}
	return nil
}

// findKotlinAssignmentTargets 扫描 AST 中形如 x.prop = value 的赋值表达式和读取表达式
func findKotlinAssignmentTargets(root *sitter.Node, src []byte, _ int) ([]kotlinDeferredWrite, []kotlinDeferredRead) {
	var writes []kotlinDeferredWrite
	var reads []kotlinDeferredRead
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "assignment" {
			for i := 0; i < int(node.ChildCount()); i++ {
				c := node.Child(i)
				if c == nil || !c.IsNamed() {
					continue
				}
				if c.Type() == "navigation_expression" {
					_, recv, field := parseKotlinNavExpr(c, src)
					if recv != "" && field != "" {
						writes = append(writes, kotlinDeferredWrite{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1})
					}
				}
			}
		}
		if node.Type() == "navigation_expression" {
			parent := node.Parent()
			if parent != nil && parent.Type() != "assignment" && parent.Type() != "call_expression" {
				_, recv, field := parseKotlinNavExpr(node, src)
				if recv != "" && field != "" {
					reads = append(reads, kotlinDeferredRead{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1})
				}
			}
		}
		for i := 0; i < int(node.ChildCount()); i++ {
			walk(node.Child(i))
		}
	}
	walk(root)
	return writes, reads
}

func parseKotlinNavExpr(node *sitter.Node, src []byte) (isCall bool, receiver, field string) {
	if node == nil || node.Type() != "navigation_expression" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() != "navigation_suffix" && receiver == "" {
			receiver = strings.TrimSpace(c.Content(src))
		}
		if c.Type() == "navigation_suffix" {
			for j := 0; j < int(c.NamedChildCount()); j++ {
				sf := c.NamedChild(j)
				if sf != nil && sf.Type() == "simple_identifier" {
					field = strings.TrimSpace(sf.Content(src))
				}
			}
		}
	}
	return
}
