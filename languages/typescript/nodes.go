package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction emits a function node
func (h *TSHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := tsExportMeta(def.Node)
	nodeAuto19 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: langutils.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto19)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto19.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto19.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}

// emitArrow emits an arrow function node
func (h *TSHandler) emitArrow(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["arrow.name"].Text
	def := m.Captures["arrow.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	meta := tsExportMeta(def.Node)
	meta[basetypes.MetaFunctionShape] = basetypes.FunctionShapeArrow
	nodeAuto31 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: langutils.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto31)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto31.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto31.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
	return name
}

// emitArrowField emits an arrow function field node inside an object literal
func (h *TSHandler) emitArrowField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	container := findEnclosingTSContainer(def.Node, src)
	nodeAuto42 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: container, Meta: map[string]any{basetypes.MetaReceiver: container, basetypes.MetaFunctionShape: basetypes.FunctionShapeArrowField}, ArgCount: langutils.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto42)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto42.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto42.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}

// emitClass emits a class node
func (h *TSHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	meta := map[string]any{}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
		meta[basetypes.MetaIsExported] = true
	}
	nodeAuto55 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto55)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto55.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto55.ID
	h.emitTSClassHeritage(def.Node, src, em.FilePath, id, em.Result, em)
	h.emitTSGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
	return id
}

// emitInterface emits an interface node
func (h *TSHandler) emitInterface(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	meta := map[string]any{}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
		meta[basetypes.MetaIsExported] = true
	}
	nodeAuto69 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindInterface, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto69)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto69.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto69.ID
	h.emitTSInterfaceHeritage(def.Node, src, em.FilePath, id, em.Result, em)
	h.emitTSGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
}

// emitTypeAlias emits a type alias node
func (h *TSHandler) emitTypeAlias(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["type.name"].Text
	def := m.Captures["type.def"]
	meta := map[string]any{basetypes.MetaTypeAlias: true}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
		meta[basetypes.MetaIsExported] = true
	}
	nodeAuto82 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto82)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto82.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto82.ID
	h.emitTSGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
	for _, target := range tsTypeAliasTargets(def.Node, src) {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageTypeScript, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeAliases, Line: def.StartLine + 1, Origin: basetypes.OriginASTInferred})

		em.Result.AddEdge(edge)
	}
}

func tsTypeAliasTargets(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	value := node.ChildByFieldName("value")
	if value == nil && node.NamedChildCount() > 0 {
		value = node.NamedChild(int(node.NamedChildCount()) - 1)
	}
	if value == nil {
		return nil
	}
	raw := strings.TrimSpace(value.Content(src))
	branches := splitTSUnionType(raw)
	if len(branches) == 0 {
		branches = []string{raw}
	}
	seen := make(map[string]struct{}, len(branches))
	result := make([]string, 0, len(branches))
	for _, branch := range branches {
		name := canonicalizeTSTypeRef(branch)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// emitEnum emits an enum node
func (h *TSHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	meta := map[string]any{basetypes.MetaEnum: true}
	if isExported(def.Node) {
		meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
		meta[basetypes.MetaIsExported] = true
	}
	nodeAuto94 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto94)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto94.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func tsExportMeta(node *sitter.Node) map[string]any {
	if !isExported(node) {
		return map[string]any{basetypes.MetaIsExported: false}
	}
	return map[string]any{
		basetypes.MetaVisibility: basetypes.VisibilityPublic,
		basetypes.MetaIsExported: true,
	}
}

// isExported checks if a node is inside an export_statement
func isExported(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	cur := node.Parent()
	for cur != nil {
		if cur.Type() == "export_statement" {
			return true
		}
		// reached module/source file level without finding export -> not exported
		if cur.Type() == "program" || cur.Type() == "module" {
			return false
		}
		cur = cur.Parent()
	}
	return false
}

// emitMethod emits a method node
func (h *TSHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	className := findEnclosingTSContainer(def.Node, src)
	// Methods with the same name in different classes are distinct symbols.
	// Include the enclosing container so a backend registry can retain all
	// implementations for later dynamic-dispatch candidate resolution.
	if !em.TryAdd(em.DupeKey("method:" + className + ":" + name)) {
		return ""
	}
	meta := tsMethodMeta(def.Node, src, className)
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: langutils.CountFieldParameterRange(def.Node, "parameters", src)}))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
	// find the already emitted type node ID to avoid reconstructing IDs and mismatching actual nodes
	typeID := findTypeNodeID(em, className)
	if typeID == "" {
		return id
	}
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})
	em.Result.AddEdge(edge)
	return id
}

// emitClassProperty emits a class property node
func (h *TSHandler) emitClassProperty(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["prop.name"].Text
	def := m.Captures["prop.def"]
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{basetypes.MetaReceiver: className}
	if typeText := extractTSPropertyType(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	if tsIsStaticMember(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if v := tsExtractVisibility(def.Node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	// combined lookup for type node (prefer already emitted nodes, fallback to unresolved target)
	if owner := findTSTypeOwnerID(em, em.Root, className, src); owner.ID != "" {
		if owner.IsResolved {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: owner.ID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
		} else {
			edge := em.Edge(tsemitter.EdgeSpec{From: id, To: owner, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})
			em.Result.AddEdge(edge)
		}
	}
}

func tsMethodMeta(node *sitter.Node, src []byte, className string) map[string]any {
	meta := map[string]any{basetypes.MetaReceiver: className}
	if tsIsStaticMember(node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if v := tsExtractVisibility(node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	return meta
}

func extractTSPropertyType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return strings.TrimSpace(typeNode.Content(src))
}

func firstTSHeritageName(node *sitter.Node, src []byte, clauseType string) string {
	names := tsHeritageNames(node, src, clauseType)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func tsHeritageNames(node *sitter.Node, src []byte, clauseType string) []string {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != clauseType {
			continue
		}
		var names []string
		for j := 0; j < int(child.NamedChildCount()); j++ {
			part := child.NamedChild(j)
			if part == nil {
				continue
			}
			text := strings.TrimSpace(part.Content(src))
			if text == "" || text == "extends" || text == "implements" || text == "," {
				continue
			}
			names = append(names, normalizeTypeName(text))
		}
		return names
	}
	return nil
}

// findTypeNodeID finds the type/interface node ID by name in the emitted node list.
func findTypeNodeID(em *tsemitter.NodeEmitter, typeName string) string {
	for _, n := range em.Result.Nodes {
		if n.Name == typeName && (n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface) {
			return n.ID
		}
	}
	return ""
}

// findTSTypeOwnerID combined lookup for type node: first search emitted nodes (supports nested classes),
// on failure, create an unresolved target (supports forward type references).
// Returns ToNode, caller chooses the correct emission method based on IsResolved.
func findTSTypeOwnerID(em *tsemitter.NodeEmitter, root *sitter.Node, className string, src []byte) basetypes.ToNode {
	// 1. First search emitted nodes (handles nested classes, generics, etc.)
	if typeID := findTypeNodeID(em, className); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	// 2. Forward reference fallback: create unresolved target, resolved later by the resolver
	//    do not construct an ID to avoid error edges pointing to non-existent nodes
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: className, IsResolved: false}
}
