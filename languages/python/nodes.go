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
	nodeAuto63 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: startLine, StartCol: int(defNode.StartPoint().Column), EndLine: endLine, EndCol: int(defNode.EndPoint().Column), TypeName: className, Meta: meta, ArgCount: countPyMethodArgs(defNode, src)})
	em.Result.AddNode(nodeAuto63)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto63.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto63.ID
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  classLine,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine}))
	h.emitPyAnnotationEdges(defNode, id, em.FilePath, startLine, src, em.Result, em.Context, annotationSeen)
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
	nodeAuto115 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: startLine, StartCol: int(defNode.StartPoint().Column), EndLine: endLine, EndCol: int(defNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: langutils.CountFieldNamedChildren(defNode, "parameters")})
	em.Result.AddNode(nodeAuto115)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto115.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto115.ID
	h.emitPyAnnotationEdges(defNode, id, em.FilePath, startLine, src, em.Result, em.Context, annotationSeen)
	h.emitPyFunctionShape(id, defNode, src, em.FilePath, startLine, em.Result)
	if body != nil {
		h.emitPyAsyncSpawns(id, body, src, em.FilePath, em.Result)
	}
	return id
}

// emitClass 鍙戝皠绫诲畾涔夎妭鐐癸紝杩斿洖绫昏妭鐐?ID锛涢噸澶嶆垨鏃犳晥鏃惰繑鍥炵┖瀛楃涓层€?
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
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  startLine,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}, em.Context)
		h.emitPyAnnotationEdges(classNode, id, em.FilePath, startLine, src, em.Result, em.Context, annotationSeen)
		return ""
	}
	meta := map[string]any{basetypes.MetaVisibility: langutils.VisibilityByUnderscore(name)}
	if doc := extractPythonDoc(classNode, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	nodeAuto156 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: startLine, StartCol: int(classNode.StartPoint().Column), EndLine: endLine, EndCol: int(classNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto156)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto156.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	id := nodeAuto156.ID
	h.emitPyExtendsEdges(classNode, src, em.FilePath, id, em.Result)
	h.emitPyAnnotationEdges(classNode, id, em.FilePath, startLine, src, em.Result, em.Context, annotationSeen)
	h.emitPyGenericParamNodes(id, classNode, src, em.FilePath, startLine, em.Result)

	// 閺嬪嫬缂撶猾璇茬摟濞?Shape 楠炶泛鍟撻崗銉ц閸ㄥ濡悙?Meta
	if shape := buildPyShape(classNode, src); shape != nil {
		// ???????? NodeEmitter ????????????????? shape ???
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
	nodeAuto192 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindVariable, Name: name, StartLine: startLine, StartCol: int(varNode.StartPoint().Column), EndLine: endLine, EndCol: int(varNode.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto192)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto192.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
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

// countPyMethodArgs 鐠佲剝鏆熼幒鎺楁珟 self/cls 閸氬海娈戦弬瑙勭《閸欏倹鏆熼弫浼村櫤
// 涓?emitPyParamNodes 浣跨敤鐩稿悓鐨勬帓闄ら€昏緫锛岀‘淇?ArgCount 涓?Param 鑺傜偣涓€鑷淬€?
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
