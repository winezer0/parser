package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- 边生成逻辑 ---

// emitTSClassHeritage 发射类继承边
func (h *TSHandler) emitTSClassHeritage(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "class_heritage", "extends_type_clause", "implements_type_clause":
			h.emitTSHeritageClause(child, src, filePath, classID, result)
		}
	}
}

// emitTSInterfaceHeritage 发射接口继承边
func (h *TSHandler) emitTSInterfaceHeritage(interfaceNode *sitter.Node, src []byte, filePath string, interfaceID string, result *basetypes.ExtractionResult) {
	if interfaceNode == nil {
		return
	}
	// 优先按 extended_clause 类型查找
	for i := 0; i < int(interfaceNode.NamedChildCount()); i++ {
		child := interfaceNode.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "extends_clause" || child.Type() == "extends_type_clause" {
			h.emitTSClauseTargets(child.Content(src), basetypes.EdgeExtends, filePath, interfaceID, int(child.StartPoint().Row)+1, result)
			return
		}
	}
	// 兜底：从源码文本中检测 extends 关键字
	raw := strings.TrimSpace(interfaceNode.Content(src))
	if idx := strings.Index(raw, "extends "); idx >= 0 {
		clause := raw[idx:]
		// 移除后面的接口体
		if bodyIdx := strings.Index(clause, "{"); bodyIdx >= 0 {
			clause = clause[:bodyIdx]
		}
		clause = strings.TrimSpace(clause)
		if clause != "" {
			line := int(interfaceNode.StartPoint().Row) + 1
			h.emitTSClauseTargets(clause, basetypes.EdgeExtends, filePath, interfaceID, line, result)
		}
	}
}

// emitTSHeritageClause 发射遗产子句边
func (h *TSHandler) emitTSHeritageClause(heritage *sitter.Node, src []byte, filePath string, fromID string, result *basetypes.ExtractionResult) {
	if heritage == nil {
		return
	}
	text := strings.TrimSpace(heritage.Content(src))
	if text == "" {
		return
	}
	line := int(heritage.StartPoint().Row) + 1

	if idx := strings.Index(text, " implements "); idx >= 0 {
		h.emitTSClauseTargets(text[:idx], basetypes.EdgeExtends, filePath, fromID, line, result)
		h.emitTSClauseTargets(text[idx+1:], basetypes.EdgeImplements, filePath, fromID, line, result)
		return
	}

	kind := basetypes.EdgeExtends
	if strings.HasPrefix(text, "implements ") || heritage.Type() == "implements_type_clause" {
		kind = basetypes.EdgeImplements
	}
	h.emitTSClauseTargets(text, kind, filePath, fromID, line, result)
}

// emitTSClauseTargets 发射子句目标边
func (h *TSHandler) emitTSClauseTargets(clause string, kind basetypes.EdgeKind, filePath string, fromID string, line int, result *basetypes.ExtractionResult) {
	clause = strings.TrimSpace(clause)
	clause = strings.TrimPrefix(clause, "extends ")
	clause = strings.TrimPrefix(clause, "implements ")
	for _, part := range strings.Split(clause, ",") {
		name := tsHeritageTargetNameFromText(part)
		if name == "" {
			continue
		}
		to := result.ToNodeID(basetypes.ToNode{
			FilePath:   filePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  line,
			StartCol:   0,
			IsResolved: true,
		})
		if !isTSNodeDefined(result, to) {
			toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
			edge := basetypes.MakeEdge(fromID, toNode, kind, filePath, line)
			result.AddEdge(edge)
			continue
		}
		toNode := basetypes.ToNode{ID: to, IsResolved: true}
		edge := basetypes.MakeEdge(fromID, toNode, kind, filePath, line)
		result.AddEdge(edge)
	}
}

// tsHeritageTargetNameFromText 从文本中提取遗产目标名称
func tsHeritageTargetNameFromText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if idx := strings.Index(raw, "<"); idx >= 0 {
		raw = raw[:idx]
	}
	if idx := strings.LastIndex(raw, "."); idx >= 0 {
		raw = raw[idx+1:]
	}
	return strings.TrimSpace(raw)
}

// emitTSMethodAnnotationEdges 发射方法级别的装饰器注解边
// 在 class_body 中查找方法节点前面的 decorator 节点
func (h *TSHandler) emitTSMethodAnnotationEdges(methodNode *sitter.Node, ownerID string, em *basetypes.NodeEmitter, src []byte, seen map[string]bool) {
	if methodNode == nil {
		return
	}
	parent := methodNode.Parent()
	if parent == nil {
		return
	}
	// 在 class_body 中查找 method 前面的 decorator 节点
	methodStart := int(methodNode.StartPoint().Row)
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil || child.Type() != "decorator" {
			continue
		}
		// decorator 必须在 method 之前（同一行或紧邻上行）
		decEnd := int(child.EndPoint().Row)
		if decEnd < methodStart || (decEnd == methodStart && child.EndPoint().Row <= methodNode.StartPoint().Row) {
			// 收集 decorator 内部调用的函数名
			for j := 0; j < int(child.NamedChildCount()); j++ {
				sub := child.NamedChild(j)
				if sub == nil {
					continue
				}
				if sub.Type() == "call_expression" {
					fn := sub.ChildByFieldName("function")
					if fn != nil {
						name := fn.Content(src)
						edgeID := string(ownerID) + "::ann::" + name
						if seen[edgeID] {
							continue
						}
						seen[edgeID] = true
						toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
						edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeAnnotated, em.FilePath, int(sub.StartPoint().Row)+1)
						em.AddEdgeObj(edge)
					}
					break
				}
				// 简单装饰器 @name 无参数
				if sub.Type() == "identifier" {
					name := sub.Content(src)
					edgeID := string(ownerID) + "::ann::" + name
					if seen[edgeID] {
						continue
					}
					seen[edgeID] = true
					toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
					edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeAnnotated, em.FilePath, int(sub.StartPoint().Row)+1)
					em.AddEdgeObj(edge)
				}
			}
		}
	}
}

// emitTSAnnotationEdges 发射注解边
func (h *TSHandler) emitTSAnnotationEdges(decorators []*sitter.Node, ownerID string, em *basetypes.NodeEmitter, src []byte, seen map[string]bool) {
	filePath := em.FilePath
	result := em.Result
	for _, dec := range decorators {
		call := nestDecoratorCall(dec)
		if call == nil {
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil {
			continue
		}
		name := fn.Content(src)
		edgeID := string(ownerID) + "::ann::" + name
		if seen[edgeID] {
			continue
		}
		seen[edgeID] = true
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeAnnotated, filePath, int(dec.StartPoint().Row)+1)
		result.AddEdge(edge)
	}
}

// classDecorators 获取类装饰器列表
func classDecorators(classNode *sitter.Node) []*sitter.Node {
	if classNode == nil {
		return nil
	}
	var decorators []*sitter.Node
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child != nil && child.Type() == "decorator" {
			decorators = append(decorators, child)
		}
	}
	return decorators
}

// nestDecoratorCall 获取装饰器嵌套调用
func nestDecoratorCall(dec *sitter.Node) *sitter.Node {
	if dec == nil {
		return nil
	}
	for i := 0; i < int(dec.NamedChildCount()); i++ {
		child := dec.NamedChild(i)
		if child != nil && child.Type() == "call_expression" {
			return child
		}
	}
	return dec
}
