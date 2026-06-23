package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoFunctionShape 发射函数签名结构化边
func emitGoFunctionShape(ownerID string, declNode *sitter.Node, paramsCap, resultCap *prequery.CapturedNode, src []byte, em *basetypes.NodeEmitter, line int, imports map[string]string) {
	if paramsCap != nil && paramsCap.Node != nil {
		emitGoParamNodes(ownerID, paramsCap.Node, src, em, line)
	}
	emitGoReturnEdges(ownerID, resultCap, src, em, line)
	emitGoGenericParamNodes(ownerID, declNode, src, em, line)
}

// emitGoParamNodes 发射参数节点
func emitGoParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		emitSingleParam(ownerID, decl, src, em, line, pos)
		pos++
	}
}

// emitSingleParam 发射单个参数节点
func emitSingleParam(ownerID string, decl *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int, pos int) {
	typeNode := decl.ChildByFieldName("type")
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil || c == typeNode {
			continue
		}
		if c.Type() != "identifier" {
			continue
		}
		name := c.Content(src)
		if name == "" || name == "_" {
			continue
		}
		paramID := string(basetypes.MakeToNodePARAM(ownerID, name, 0).ToNodeID())
		em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
			ID: basetypes.NodeString(paramID), Kind: basetypes.KindParam, Name: name,
			FilePath: em.FilePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaPosition: pos},
		})
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(paramID), To: basetypes.NodeString(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: em.FilePath, Line: line,
		})
		emitParamTypeEdge(paramID, typeNode, src, em, line)
	}
}

// emitParamTypeEdge 发射参数类型边
// 简单类型（type_identifier/qualified_type）：param --typed_as--> type
// 复合类型（slice/pointer/map/array）：param --typed_as--> container_concept
//
//	container --composes--> element(s)（递归展开嵌套）
func emitParamTypeEdge(paramID string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		emitParamSimpleType(paramID, typeNode, src, em, line)
	case "pointer_type":
		emitTypedAsConceptPtr(paramID, "pointer", typeNode, src, em, line)
	case "slice_type":
		emitTypedAsConcept(paramID, "slice", typeNode, src, em, line)
	case "array_type":
		emitTypedAsConcept(paramID, "array", typeNode, src, em, line)
	case "map_type":
		emitTypedAsConceptMulti(paramID, "map", typeNode, src, em, line)
	default:
		// generic_type 等未知类型回退到文本规范处理
		emitParamSimpleType(paramID, typeNode, src, em, line)
	}
}

// emitParamSimpleType 发射简单参数类型边（文本提取）
func emitParamSimpleType(paramID string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	typeName := canonicalizeGoTypeRef(typeNode.Content(src))
	if typeName == "" {
		return
	}
	toNode := basetypes.MakeToNodeTYPE("", typeName, "")
	edge := basetypes.MakeEdge(basetypes.NodeString(paramID), toNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.Edges = append(em.Result.Edges, edge)
}

// emitTypedAsConcept 发射单一子元素（"element" 字段）的复合类型边
// 适用于 slice_type、array_type
func emitTypedAsConcept(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	child := typeNode.ChildByFieldName("element")
	if child == nil {
		return
	}
	containerNode := basetypes.MakeToNodeTYPE("", concept, "")
	edge := basetypes.MakeEdge(basetypes.NodeString(paramID), containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.Edges = append(em.Result.Edges, edge)
	emitGoCompositeType(containerNode, child, src, em, line)
}

// emitTypedAsConceptPtr 发射指针类型边
// tree-sitter-go 中 pointer_type 的子节点没有字段名，通过 NamedChild(0) 获取内部类型
func emitTypedAsConceptPtr(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode.NamedChildCount() == 0 {
		return
	}
	containerNode := basetypes.MakeToNodeTYPE("", concept, "")
	edge := basetypes.MakeEdge(basetypes.NodeString(paramID), containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.Edges = append(em.Result.Edges, edge)
	emitGoCompositeType(containerNode, typeNode.NamedChild(0), src, em, line)
}

// emitTypedAsConceptMulti 发射多子元素的复合类型边
// param --typed_as--> [concept]; [concept] --composes--> [child1], [concept] --composes--> [child2]
func emitTypedAsConceptMulti(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	containerNode := basetypes.MakeToNodeTYPE("", concept, "")
	edge := basetypes.MakeEdge(basetypes.NodeString(paramID), containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.Edges = append(em.Result.Edges, edge)
	if key := typeNode.ChildByFieldName("key"); key != nil {
		emitGoCompositeType(containerNode, key, src, em, line)
	}
	if val := typeNode.ChildByFieldName("value"); val != nil {
		emitGoCompositeType(containerNode, val, src, em, line)
	}
}

// emitGoCompositeType 递归发射复合类型的元素关系（composes 边）
// parentNode 为上一层的容器 ToNode，typeNode 为子类型 AST 节点
func emitGoCompositeType(parentNode basetypes.ToNode, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.MakeToNodeTYPE("", typeName, "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)

	case "pointer_type":
		childNode := basetypes.MakeToNodeTYPE("", "pointer", "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
		if typeNode.NamedChildCount() > 0 {
			emitGoCompositeType(childNode, typeNode.NamedChild(0), src, em, line)
		}

	case "slice_type":
		childNode := basetypes.MakeToNodeTYPE("", "slice", "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "array_type":
		childNode := basetypes.MakeToNodeTYPE("", "array", "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "map_type":
		childNode := basetypes.MakeToNodeTYPE("", "map", "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
		if key := typeNode.ChildByFieldName("key"); key != nil {
			emitGoCompositeType(childNode, key, src, em, line)
		}
		if val := typeNode.ChildByFieldName("value"); val != nil {
			emitGoCompositeType(childNode, val, src, em, line)
		}

	default:
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.MakeToNodeTYPE("", typeName, "")
		edge := basetypes.MakeEdge(parentNode.EncodeToNode(), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
	}
}

// emitGoReturnEdges 发射返回值边（支持多返回值）
func emitGoReturnEdges(ownerID string, resultCap *prequery.CapturedNode, src []byte, em *basetypes.NodeEmitter, line int) {
	if resultCap == nil || resultCap.Text == "" {
		return
	}
	types := splitGoReturnTypes(resultCap.Text)
	for i, t := range types {
		rt := canonicalizeGoTypeRef(t)
		if rt == "" {
			continue
		}
		toNode := basetypes.MakeToNodeTYPE("", rt, "")
		edge := basetypes.MakeEdge(basetypes.NodeString(ownerID), toNode, basetypes.EdgeReturns, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		if len(types) > 1 {
			if edge.Meta == nil {
				edge.Meta = map[string]any{}
			}
			edge.Meta[basetypes.MetaReturnPosition] = i
		}
		em.Result.Edges = append(em.Result.Edges, edge)
	}
}

// splitGoReturnTypes 分割多返回值类型字符串
func splitGoReturnTypes(text string) []string {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}
	return strings.Split(s, ",")
}
