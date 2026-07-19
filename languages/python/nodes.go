package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PyHandler) emitFunction(
	defNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	nameNode := defNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	startLine := int(defNode.StartPoint().Row) + 1
	endLine := int(defNode.EndPoint().Row) + 1

	doc := extractPythonDoc(defNode, src)
	visibility := langutils.VisibilityByUnderscore(name)

	className, classLine := pyDirectClassParent(defNode, src)
	if className != "" {
		return h.emitMethodNode(name, className, classLine, doc, visibility,
			startLine, endLine, defNode, src, em, annotationSeen)
	}
	return h.emitFunctionNode(name, doc, visibility,
		startLine, endLine, defNode, src, em, annotationSeen)
}

func (h *PyHandler) emitMethodNode(
	name, className string, classLine int, doc, visibility string,
	startLine, endLine int,
	defNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	if !em.TryAdd(em.DupeKey(className + "." + name)) {
		return ""
	}
	returnType := pyReturnTypeRaw(defNode, src)
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaSignature:  "def " + name + "(...)",
		basetypes.MetaVisibility: visibility,
	}
	if returnType != "" {
		meta[basetypes.MetaReturnType] = canonicalizePyTypeRef(returnType)
	}
	if doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	body := defNode.ChildByFieldName("body")
	if body != nil {
		cyc, cog, loop := langutils.BodyComplexityMetrics(body, basetypes.LanguagePython)
		if cyc > 1 || cog > 1 || loop > 0 {
			langutils.ApplyComplexityMeta(meta, cyc, cog, loop)
		}
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindMethod, name, startLine, int(defNode.StartPoint().Column), endLine, int(defNode.EndPoint().Column), className, meta, countPyMethodArgs(defNode, src)))
	typeID := em.ToNodeID(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  classLine,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	})
	em.Result.AddEdge(em.NewMemberOfEdge(id, typeID, startLine))
	h.emitPyAnnotationEdges(defNode, id, em.FilePath, startLine, src, em.Result, annotationSeen)
	h.emitPyFunctionShape(id, defNode, src, em.FilePath, startLine, em.Result)
	if body != nil {
		h.emitPyAsyncSpawns(id, body, src, em.FilePath, em.Result)
	}
	return id
}

func (h *PyHandler) emitFunctionNode(
	name, doc, visibility string,
	startLine, endLine int,
	defNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	if doc == "" && src != nil {
		doc = langutils.ExtractDocAbove(src, int(defNode.StartPoint().Row), langutils.DocLangHash)
	}
	returnType := pyReturnTypeRaw(defNode, src)
	meta := map[string]any{
		basetypes.MetaSignature:  "def " + name + "(...)",
		basetypes.MetaVisibility: visibility,
	}
	if returnType != "" {
		meta[basetypes.MetaReturnType] = canonicalizePyTypeRef(returnType)
	}
	if doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	body := defNode.ChildByFieldName("body")
	if body != nil {
		cyc, cog, loop := langutils.BodyComplexityMetrics(body, basetypes.LanguagePython)
		if cyc > 1 || cog > 1 || loop > 0 {
			langutils.ApplyComplexityMeta(meta, cyc, cog, loop)
		}
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, startLine, int(defNode.StartPoint().Column), endLine, int(defNode.EndPoint().Column), "", meta, langutils.CountFieldNamedChildren(defNode, "parameters")))
	h.emitPyAnnotationEdges(defNode, id, em.FilePath, startLine, src, em.Result, annotationSeen)
	h.emitPyFunctionShape(id, defNode, src, em.FilePath, startLine, em.Result)
	if body != nil {
		h.emitPyAsyncSpawns(id, body, src, em.FilePath, em.Result)
	}
	return id
}

// emitClass 发射类定义节点，返回类节点 ID；重复或无效时返回空字符串。
func (h *PyHandler) emitClass(
	classNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	annotationSeen map[string]bool,
) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	startLine := int(classNode.StartPoint().Row) + 1
	endLine := int(classNode.EndPoint().Row) + 1
	if !em.TryAdd(em.DupeKey(name)) {
		id := em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  startLine,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})
		h.emitPyAnnotationEdges(classNode, id, em.FilePath, startLine, src, em.Result, annotationSeen)
		return ""
	}
	meta := map[string]any{basetypes.MetaVisibility: langutils.VisibilityByUnderscore(name)}
	if doc := extractPythonDoc(classNode, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, startLine, int(classNode.StartPoint().Column), endLine, int(classNode.EndPoint().Column), "", meta, nil))
	h.emitPyExtendsEdges(classNode, src, em.FilePath, id, em.Result)
	h.emitPyAnnotationEdges(classNode, id, em.FilePath, startLine, src, em.Result, annotationSeen)
	h.emitPyGenericParamNodes(id, classNode, src, em.FilePath, startLine, em.Result)

	// 鏋勫缓绫诲瓧娈?Shape 骞跺啓鍏ョ被鍨嬭妭鐐?Meta
	if shape := buildPyShape(classNode, src); shape != nil {
		// NewNodeAndDefines 通过 em.Result.AddNodeEdge 写入节点，取最后一个即当前类型节点
		typeNode := em.Result.Nodes[len(em.Result.Nodes)-1]
		if typeNode.Meta == nil {
			typeNode.Meta = map[string]any{}
		}
		typeNode.Meta[basetypes.MetaShape] = shape
	}

	return id
}

func (h *PyHandler) emitTopLevelVar(
	varNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
) {
	nameNode := varNode.ChildByFieldName("left")
	if nameNode == nil || nameNode.Type() != "identifier" {
		return
	}
	name := nameNode.Content(src)
	if name == "" || name[0] == '_' {
		return
	}
	startLine := int(varNode.StartPoint().Row) + 1
	endLine := int(varNode.EndPoint().Row) + 1
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: langutils.VisibilityByUnderscore(name)}
	em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindVariable, name, startLine, int(varNode.StartPoint().Column), endLine, int(varNode.EndPoint().Column), "", meta, nil))
}

func extractPythonDoc(defNode *sitter.Node, src []byte) string {
	body := defNode.ChildByFieldName("body")
	if body == nil {
		return ""
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil || child.Type() != "expression_statement" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			inner := child.NamedChild(j)
			if inner == nil {
				continue
			}
			innerType := inner.Type()
			if innerType == "string" || innerType == "concatenated_string" || innerType == "parenthesized_string" {
				return langutils.ExtractPyDocstring(inner.Content(src))
			}
		}
	}
	return ""
}

func pyDirectClassParent(defNode *sitter.Node, src []byte) (string, int) {
	if defNode == nil {
		return "", 0
	}
	parent := defNode.Parent()
	if parent == nil {
		return "", 0
	}
	pt := parent.Type()
	if pt == "block" {
		grandparent := parent.Parent()
		if grandparent != nil && grandparent.Type() == "class_definition" {
			return pyClassName(grandparent, src), int(grandparent.StartPoint().Row) + 1
		}
	}
	if pt == "decorated_definition" {
		decoratedParent := parent.Parent()
		if decoratedParent != nil && decoratedParent.Type() == "block" {
			gp := decoratedParent.Parent()
			if gp != nil && gp.Type() == "class_definition" {
				return pyClassName(gp, src), int(gp.StartPoint().Row) + 1
			}
		}
	}
	return "", 0
}

func pyClassName(classNode *sitter.Node, src []byte) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode != nil {
		return nameNode.Content(src)
	}
	return ""
}

// countPyMethodArgs 璁℃暟鎺掗櫎 self/cls 鍚庣殑鏂规硶鍙傛暟鏁伴噺
// 与 emitPyParamNodes 使用相同的排除逻辑，确保 ArgCount 与 Param 节点一致。
func countPyMethodArgs(defNode *sitter.Node, src []byte) *int {
	params := defNode.ChildByFieldName("parameters")
	if params == nil {
		return nil
	}
	count := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name == "" || name == "self" || name == "cls" || name == "_" {
			continue
		}
		count++
	}
	return langutils.IntPtr(count)
}
