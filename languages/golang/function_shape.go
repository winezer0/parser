package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoFunctionShape 发射函数签名结构化边
func (h *GoHandler) emitGoFunctionShape(ownerID string, declNode *sitter.Node, paramsCap, resultCap *prequery.CapturedNode, src []byte, em *basetypes.NodeEmitter, line int, imports map[string]string) {
	if paramsCap != nil && paramsCap.Node != nil {
		h.emitGoParamNodes(ownerID, paramsCap.Node, src, em, line)
	}
	h.emitGoReturnEdges(ownerID, resultCap, src, em, line, imports)
	h.emitGoGenericParamNodes(ownerID, declNode, src, em, line)
}

// emitGoParamNodes 发射参数节点
func (h *GoHandler) emitGoParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if paramList == nil {
		return
	}
	ctx := &goParamEmitCtx{ownerID: ownerID, src: src, em: em, ownerLine: line}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		h.emitSingleParam(ctx, decl)
	}
}

type goParamEmitCtx struct {
	ownerID   string
	src       []byte
	em        *basetypes.NodeEmitter
	ownerLine int
	nextPos   int
}

// emitSingleParam 发射单个参数节点
func (h *GoHandler) emitSingleParam(ctx *goParamEmitCtx, decl *sitter.Node) {
	typeNode := decl.ChildByFieldName("type")
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil || c == typeNode {
			continue
		}
		if c.Type() != "identifier" {
			continue
		}
		name := c.Content(ctx.src)
		if name == "" || name == "_" {
			continue
		}
		line := int(c.StartPoint().Row) + 1
		col := int(c.StartPoint().Column)
		node := &basetypes.Node{
			Kind:     basetypes.KindParam,
			Name:     name,
			FilePath: ctx.em.FilePath, StartLine: line, StartCol: col, EndLine: line, EndCol: int(c.EndPoint().Column),
			Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaPosition: ctx.nextPos},
		}
		ctx.em.PrepareNode(node)
		ctx.em.Result.AddNode(ctx.em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: node.ID, To: ctx.ownerID, Kind: basetypes.EdgeParamOf,
			SourceFile: ctx.em.FilePath, Line: ctx.ownerLine,
		}
		ctx.em.Result.AddEdge(ctx.em.PrepareEdge(edge))
		h.emitParamTypeEdge(node.ID, typeNode, ctx.src, ctx.em, line)
		ctx.nextPos++
	}
}

// emitParamTypeEdge 鍙戝皠鍙傛暟绫诲瀷杈?// 绠€鍗曠被鍨嬶紙type_identifier/qualified_type锛夛細param --typed_as--> type
// 澶嶅悎绫诲瀷锛坰lice/pointer/map/array锛夛細param --typed_as--> container_concept
//
//	container --composes--> element(s)锛堥€掑綊灞曞紑宓屽锛?
func (h *GoHandler) emitParamTypeEdge(paramID string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		h.emitParamSimpleType(paramID, typeNode, src, em, line)
	case "pointer_type":
		h.emitTypedAsConceptPtr(paramID, "pointer", typeNode, src, em, line)
	case "slice_type":
		h.emitTypedAsConcept(paramID, "slice", typeNode, src, em, line)
	case "array_type":
		h.emitTypedAsConcept(paramID, "array", typeNode, src, em, line)
	case "map_type":
		h.emitTypedAsConceptMulti(paramID, "map", typeNode, src, em, line)
	default:
		// generic_type 等未知类型回退到文本规范处理
		h.emitParamSimpleType(paramID, typeNode, src, em, line)
	}
}

// emitParamSimpleType 发射简单参数类型边（文本提取）
func (h *GoHandler) emitParamSimpleType(paramID string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	typeName := canonicalizeGoTypeRef(typeNode.Content(src))
	if typeName == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
	edge := basetypes.MakeEdge(paramID, toNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitTypedAsConcept 鍙戝皠鍗曚竴瀛愬厓绱狅紙"element" 瀛楁锛夌殑澶嶅悎绫诲瀷杈?// 閫傜敤浜?slice_type銆乤rray_type
func (h *GoHandler) emitTypedAsConcept(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	child := typeNode.ChildByFieldName("element")
	if child == nil {
		return
	}
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := basetypes.MakeEdge(paramID, containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoCompositeType(containerNode, child, src, em, line)
}

// emitTypedAsConceptPtr 鍙戝皠鎸囬拡绫诲瀷杈?// tree-sitter-go 涓?pointer_type 鐨勫瓙鑺傜偣娌℃湁瀛楁鍚嶏紝閫氳繃 NamedChild(0) 鑾峰彇鍐呴儴绫诲瀷
func (h *GoHandler) emitTypedAsConceptPtr(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode.NamedChildCount() == 0 {
		return
	}
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := basetypes.MakeEdge(paramID, containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoCompositeType(containerNode, typeNode.NamedChild(0), src, em, line)
}

// emitTypedAsConceptMulti 发射多子元素的复合类型边
// param --typed_as--> [concept]; [concept] --composes--> [child1], [concept] --composes--> [child2]
func (h *GoHandler) emitTypedAsConceptMulti(paramID, concept string, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := basetypes.MakeEdge(paramID, containerNode, basetypes.EdgeTypedAs, em.FilePath, line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	if key := typeNode.ChildByFieldName("key"); key != nil {
		h.emitGoCompositeType(containerNode, key, src, em, line)
	}
	if val := typeNode.ChildByFieldName("value"); val != nil {
		h.emitGoCompositeType(containerNode, val, src, em, line)
	}
}

// emitGoCompositeType 递归发射复合类型的元素关系（composes 边）
// parentNode 为上一层的容器 ToNode，typeNode 为子类型 AST 节点
func (h *GoHandler) emitGoCompositeType(parentNode basetypes.ToNode, typeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))

	case "pointer_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "pointer", Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if typeNode.NamedChildCount() > 0 {
			h.emitGoCompositeType(childNode, typeNode.NamedChild(0), src, em, line)
		}

	case "slice_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "slice", Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			h.emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "array_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "array", Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			h.emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "map_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "map", Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if key := typeNode.ChildByFieldName("key"); key != nil {
			h.emitGoCompositeType(childNode, key, src, em, line)
		}
		if val := typeNode.ChildByFieldName("value"); val != nil {
			h.emitGoCompositeType(childNode, val, src, em, line)
		}

	default:
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
		edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(parentNode, em.Context), childNode, basetypes.EdgeComposes, em.FilePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoReturnEdges 发射返回值边（支持多返回值）
func (h *GoHandler) emitGoReturnEdges(ownerID string, resultCap *prequery.CapturedNode, src []byte, em *basetypes.NodeEmitter, line int, imports map[string]string) {
	if resultCap == nil || resultCap.Text == "" {
		return
	}
	types := splitGoReturnTypes(resultCap.Text)
	for i, t := range types {
		toNode, source := goReturnTypeToNode(t, imports)
		if toNode.Name == "" {
			continue
		}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeReturns, em.FilePath, line)
		edge.Source = source
		edge.Origin = basetypes.OriginASTInferred
		if len(types) > 1 {
			if edge.Meta == nil {
				edge.Meta = map[string]any{}
			}
			edge.Meta[basetypes.MetaReturnPosition] = i
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func goReturnTypeToNode(raw string, imports map[string]string) (basetypes.ToNode, string) {
	typeName := canonicalizeGoTypeRef(raw)
	if typeName == "" {
		return basetypes.ToNode{}, basetypes.SourceUnknown
	}
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindType,
		Name:       typeName,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}
	alias, name := splitGoQualifiedType(raw)
	if alias == "" || name == "" {
		return toNode, basetypes.SourceUnknown
	}
	importPath := imports[alias]
	if !stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return toNode, basetypes.SourceUnknown
	}
	toNode.Name = name
	toNode.PkgName = importPath
	return toNode, basetypes.SourceStd
}

func splitGoQualifiedType(raw string) (string, string) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimPrefix(s, "[]")
	if idx := strings.IndexByte(s, '['); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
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
