package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJavaFunctionShape 发射方法的参数节点、返回类型边和泛型参数节点
func emitJavaFunctionShape(ownerID string, methodNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult) {
	if methodNode == nil {
		return
	}
	if params := javaFormalParameters(methodNode); params != nil {
		emitJavaParamNodes(ownerID, params, src, filePath, declLine, result)
	}
	if rt := javaReturnTypeRaw(methodNode, src); rt != "" {
		emitJavaReturnEdges(ownerID, rt, filePath, declLine, result)
	}
	emitJavaGenericParamNodes(ownerID, methodNode, src, filePath, declLine, result)
}

// javaFormalParameters 获取方法的参数列表节点
func javaFormalParameters(methodNode *sitter.Node) *sitter.Node {
	if p := methodNode.ChildByFieldName("parameters"); p != nil {
		return p
	}
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c != nil && c.Type() == "formal_parameters" {
			return c
		}
	}
	return nil
}

// emitJavaParamNodes 发射参数节点和相关边
func emitJavaParamNodes(ownerID string, params *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult) {
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		decl := params.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		if t != "formal_parameter" && t != "spread_parameter" {
			continue
		}
		isVariadic := t == "spread_parameter"
		var name, typeRaw string
		if n := decl.ChildByFieldName("name"); n != nil {
			name = n.Content(src)
		}
		if ty := decl.ChildByFieldName("type"); ty != nil {
			typeRaw = strings.TrimSpace(ty.Content(src))
		}
		// 某些语法结构（spread_parameter）将名称包装在 variable_declarator 中
		if name == "" {
			for j := 0; j < int(decl.NamedChildCount()); j++ {
				c := decl.NamedChild(j)
				if c == nil {
					continue
				}
				if c.Type() == "identifier" {
					name = c.Content(src)
					break
				}
				if c.Type() == "variable_declarator" {
					if vn := c.ChildByFieldName("name"); vn != nil {
						name = vn.Content(src)
						break
					}
				}
			}
		}
		if name == "" || name == "_" {
			continue
		}
		paramID := string(basetypes.MakeToNodePARAM(ownerID, name, pos).ToNodeID())
		meta := map[string]any{basetypes.MetaPosition: pos}
		if isVariadic {
			meta[basetypes.MetaVariadic] = true
		}
		if typeRaw != "" {
			meta["type"] = typeRaw
		}
		startLine := int(decl.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		result.Nodes = append(result.Nodes, &basetypes.Node{
			ID:        basetypes.NodeString(paramID),
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(decl.EndPoint().Row) + 1,
			Language:  basetypes.LanguageJava,
			Meta:      meta,
		})
		// EdgeParamOf 边（使用 ToNode）
		edge := basetypes.MakeEdge(basetypes.NodeString(paramID), basetypes.ToNode{ID: basetypes.NodeString(ownerID), IsResolved: true}, basetypes.EdgeParamOf, filePath, startLine)
		edge.Origin = basetypes.OriginASTResolved
		result.Edges = append(result.Edges, edge)
		if canon := canonicalizeJavaTypeRef(typeRaw); canon != "" && !isJavaPrimitive(canon) {
			// EdgeTypedAs 边（使用 ToNode）
			toNode := basetypes.MakeToNodeTYPE("", canon, "")
			edge := basetypes.MakeEdge(basetypes.NodeString(paramID), toNode, basetypes.EdgeTypedAs, filePath, startLine)
			edge.Origin = basetypes.OriginASTInferred
			result.Edges = append(result.Edges, edge)
		}
		pos++
	}
}

// javaReturnTypeRaw 获取方法的原始返回类型文本
func javaReturnTypeRaw(methodNode *sitter.Node, src []byte) string {
	if rt := methodNode.ChildByFieldName("type"); rt != nil {
		return strings.TrimSpace(rt.Content(src))
	}
	return ""
}

// emitJavaReturnEdges 发射返回类型边
func emitJavaReturnEdges(ownerID, returnText, filePath string, line int, result *basetypes.ExtractionResult) {
	if returnText == "" {
		return
	}
	t := canonicalizeJavaTypeRef(returnText)
	if t == "" || isJavaPrimitive(t) {
		return
	}
	// EdgeReturns 边（使用 ToNode）
	toNode := basetypes.MakeToNodeTYPE("", t, "")
	edge := basetypes.MakeEdgeWithMeta(basetypes.NodeString(ownerID), toNode, basetypes.EdgeReturns, filePath, line, map[string]any{basetypes.MetaPosition: 0})
	edge.Origin = basetypes.OriginASTInferred
	result.Edges = append(result.Edges, edge)
}

// emitJavaGenericParamNodes 发射泛型参数节点
func emitJavaGenericParamNodes(ownerID string, methodNode *sitter.Node, src []byte, filePath string, line int, result *basetypes.ExtractionResult) {
	tparams := methodNode.ChildByFieldName("type_parameters")
	if tparams == nil {
		// 查找未命名的 type_parameters 子节点
		for i := 0; i < int(methodNode.NamedChildCount()); i++ {
			c := methodNode.NamedChild(i)
			if c != nil && c.Type() == "type_parameters" {
				tparams = c
				break
			}
		}
	}
	if tparams == nil {
		return
	}
	for i := 0; i < int(tparams.NamedChildCount()); i++ {
		tp := tparams.NamedChild(i)
		if tp == nil || tp.Type() != "type_parameter" {
			continue
		}
		var name, bound string
		for j := 0; j < int(tp.NamedChildCount()); j++ {
			c := tp.NamedChild(j)
			if c == nil {
				continue
			}
			if c.Type() == "type_identifier" && name == "" {
				name = c.Content(src)
			}
			if c.Type() == "type_bound" {
				bound = strings.TrimSpace(c.Content(src))
				bound = strings.TrimPrefix(bound, "extends ")
			}
		}
		if name == "" {
			continue
		}
		gpID := ownerID + "#tparam:" + name
		meta := map[string]any{}
		if bound != "" {
			meta[basetypes.MetaBound] = bound
		}
		result.Nodes = append(result.Nodes, &basetypes.Node{
			ID:        basetypes.NodeString(gpID),
			Kind:      basetypes.KindGenericParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: line,
			EndLine:   line,
			Language:  basetypes.LanguageJava,
			Meta:      meta,
		})
		// EdgeMemberOf 边（使用 ToNode）
		edge := basetypes.MakeEdge(basetypes.NodeString(gpID), basetypes.ToNode{ID: basetypes.NodeString(ownerID), IsResolved: true}, basetypes.EdgeMemberOf, filePath, line)
		edge.Origin = basetypes.OriginASTResolved
		result.Edges = append(result.Edges, edge)
		if bound != "" {
			canonical := canonicalizeJavaTypeRef(bound)
			if canonical != "" {
				// EdgeExtends 边（使用 ToNode）
				toNode := basetypes.MakeToNodeTYPE("", canonical, "")
				edge := basetypes.MakeEdge(basetypes.NodeString(gpID), toNode, basetypes.EdgeExtends, filePath, line)
				edge.Origin = basetypes.OriginASTInferred
				result.Edges = append(result.Edges, edge)
			}
		}
		// typed_as 边：带边界时指向边界类型，无边界时兜底为 TypeNameAny
		typedAsType := bound
		if typedAsType == "" {
			typedAsType = basetypes.TypeNameAny
		} else {
			typedAsType = canonicalizeJavaTypeRef(typedAsType)
			if typedAsType == "" {
				typedAsType = basetypes.TypeNameAny
			}
		}
		toNodeTA := basetypes.MakeToNodeTYPE("", typedAsType, "")
		edgeTA := basetypes.MakeEdge(basetypes.NodeString(gpID), toNodeTA, basetypes.EdgeTypedAs, filePath, line)
		edgeTA.Origin = basetypes.OriginASTInferred
		result.Edges = append(result.Edges, edgeTA)
	}
}
