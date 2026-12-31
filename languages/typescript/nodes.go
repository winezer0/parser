package typescript

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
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
	nodeAuto19 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: arity.CountFieldParameterRange(def.Node, "parameters", src)})
	em.Result.AddNode(nodeAuto19)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto19.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto19.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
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
	nodeAuto31 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: tsCallableArity(def.Node, src)})
	em.Result.AddNode(nodeAuto31)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto31.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto31.ID
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	return name
}

// emitArrowField emits an arrow function field node inside an object literal
func (h *TSHandler) emitArrowField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	arrow := m.Captures["objfn.body"]
	if arrow == nil || arrow.Node == nil {
		return
	}
	container := findEnclosingTSContainer(def.Node, src)
	nodeAuto42 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: container, Meta: map[string]any{basetypes.MetaReceiver: container, basetypes.MetaFunctionShape: basetypes.FunctionShapeArrowField}, ArgCount: tsCallableArity(arrow.Node, src)})
	em.Result.AddNode(nodeAuto42)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto42.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto42.ID
	h.emitTSFunctionShape(arrow.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, arrow.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// tsCallableArity counts parenthesized and bare arrow parameters.
func tsCallableArity(node *sitter.Node, src []byte) *basetypes.ArityRange {
	callable := tsCallableNode(node)
	if callable == nil {
		return nil
	}
	if callable.Type() == "arrow_function" && callable.ChildByFieldName("parameter") != nil {
		return basetypes.ArityPtr(basetypes.ExactArity(1))
	}
	return arity.CountFieldParameterRange(callable, "parameters", src)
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
	nodeAuto55 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto55)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto55.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto55.ID
	h.emitTSClassHeritage(def.Node, src, em.FilePath, id, em.Result, em)
	h.emitTSGenericParamNodes(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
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
	nodeAuto69 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindInterface, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto69)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto69.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto69.ID
	h.emitTSInterfaceHeritage(def.Node, src, em.FilePath, id, em.Result, em)
	h.emitTSGenericParamNodes(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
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
	nodeAuto82 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto82)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto82.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto82.ID
	h.emitTSGenericParamNodes(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	for _, target := range tsTypeAliasTargets(def.Node, src) {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageTypeScript, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeAliases, Line: basetypes.SourceLineFromZeroBased(def.StartLine), Origin: basetypes.OriginASTInferred})

		em.Result.AddEdge(edge)
	}
}

func tsTypeAliasTargets(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	value := node.ChildByFieldName("value")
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
	nodeAuto94 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto94)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto94.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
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
	if !em.TryAdd(em.DupeKey("method:" + strconv.FormatUint(uint64(def.Node.StartByte()), 10))) {
		return ""
	}
	meta := tsMethodMeta(def.Node, src, className)
	meta[basetypes.MetaReceiverBinding] = basetypes.CallReceiverNone
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: arity.CountFieldParameterRange(def.Node, "parameters", src)}))
	h.emitTSFunctionShape(def.Node, src, em.Result.Nodes[len(em.Result.Nodes)-1])
	h.emitTSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	// find the already emitted type node ID to avoid reconstructing IDs and mismatching actual nodes
	typeID := tsIndexSignatureOwnerID(def.Node, className, em.Result)
	if typeID == "" {
		return id
	}
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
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
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindField, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	if ownerID := tsIndexSignatureOwnerID(def.Node, className, em.Result); ownerID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
}

// emitTSClassFieldClosureFacts attaches field initializer closures to their class.
func (h *TSHandler) emitTSClassFieldClosureFacts(src []byte, em *tsemitter.NodeEmitter, syntaxIDs map[uint32]string) {
	walkTSNodes(em.Root, func(field *sitter.Node) bool {
		if field.Type() != "public_field_definition" {
			return true
		}
		value := field.ChildByFieldName("value")
		if value == nil {
			return false
		}
		className := findEnclosingTSContainer(field, src)
		if classID := tsIndexSignatureOwnerID(field, className, em.Result); classID != "" {
			h.emitTSClosureFacts(classID, value, src, em, syntaxIDs)
		}
		return false
	})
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
