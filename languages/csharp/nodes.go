package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/declarations"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// csharpMemberSpec keeps declaration spans and member evidence together.
type csharpMemberSpec struct {
	name        string
	kind        basetypes.NodeKind
	declaration *sitter.Node
	argCount    *basetypes.ArityRange
	meta        map[string]any
	typeName    string
}

// csAddMemberNode emits exact member identities, including same-line overloads.
func csAddMemberNode(em *tsemitter.NodeEmitter, spec csharpMemberSpec) string {
	at, end := spec.declaration.StartPoint(), spec.declaration.EndPoint()
	n := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: spec.kind, Name: spec.name,
		StartLine: basetypes.SourceLineFromTreeSitterRow(at.Row), EndLine: basetypes.SourceLineFromTreeSitterRow(end.Row),
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(at.Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(end.Column),
		Language: basetypes.LanguageCSharp, ArgCount: spec.argCount, Meta: spec.meta, TypeName: spec.typeName,
	})
	if !em.TryAddID(n.ID) {
		return ""
	}
	em.Result.AddNode(n)
	return n.ID
}

func (h *CSharpHandler) emitNamespace(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	nameCap := m.Captures["ns.name"]
	if nameCap == nil {
		return
	}
	name := nameCap.Text
	def := m.Captures["ns.def"]
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindPackage, Name: name,
		StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCSharp,
	})
	if !em.TryAddID(node.ID) {
		return
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *CSharpHandler) emitContainer(m prequery.QueryResult, kind string, nodeKind basetypes.NodeKind, em *tsemitter.NodeEmitter, src []byte) {
	var nameCap *prequery.CapturedNode
	var def *prequery.CapturedNode
	switch kind {
	case "class":
		nameCap = m.Captures["class.name"]
		def = m.Captures["class.def"]
	case "iface":
		nameCap = m.Captures["iface.name"]
		def = m.Captures["iface.def"]
	case "struct":
		nameCap = m.Captures["struct.name"]
		def = m.Captures["struct.def"]
	case "record":
		nameCap = m.Captures["record.name"]
		def = m.Captures["record.def"]
	case basetypes.MetaEnum:
		nameCap = m.Captures["enum.name"]
		def = m.Captures["enum.def"]
	}
	if nameCap == nil || def == nil {
		return
	}
	name := nameCap.Text
	meta := map[string]any{basetypes.MetaKind: kind}
	stampCSharpDeclaration(meta, nameCap.Node)
	meta[basetypes.MetaVisibility] = declarations.Visibility(def.Node, src, basetypes.VisibilityInternal)
	if findEnclosingCSharpContainerNode(def.Node) == nil && def.Node.ChildByFieldName("type_parameters") == nil && hasCSharpModifier(def.Node, src, "partial") {
		meta[basetypes.MetaCSharpPartialType] = true
	}
	elems := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: nodeKind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(def.Node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(def.Node.EndPoint().Column),
		Language: basetypes.LanguageCSharp, Meta: meta,
	})
	if !em.TryAddID(elems.ID) {
		return
	}

	em.Result.AddNode(elems)
	if parent := findEnclosingCSharpContainerNode(def.Node); parent != nil {
		parentID := csharpContainerID(em.FilePath, parent, src, em.PkgName, em)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: parentID, To: basetypes.ToNode{ID: elems.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: elems.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	emitCSharpGenericParams(elems.ID, def.Node, src, em)
	h.emitContainerTypeRelations(def.Node, src, elems.ID, kind, em)
}

func (h *CSharpHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaVisibility: declarations.MemberVisibility(def.Node, container, src)}
	stampCSharpDeclaration(meta, m.Captures["method.name"].Node)
	if isStaticMember(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
		stampCSharpExtensionReceiver(def.Node, src, meta)
	}
	stampCSharpDeclaration(meta, def.Node.ChildByFieldName("name"))
	stampCSharpFunctionShape(def.Node, src, meta)
	if meta[basetypes.MetaCSharpExtensionReceiver] == nil {
		meta[basetypes.MetaReceiverBinding] = basetypes.CallReceiverNone
	}
	id := csAddMemberNode(em, csharpMemberSpec{name: name, kind: basetypes.KindMethod, declaration: def.Node, argCount: csharpParameterArity(def.Node, src), meta: meta, typeName: className})
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	emitCSharpGenericParams(id, def.Node, src, em)
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, basetypes.SourceLineFromZeroBased(def.StartLine), em)
}

func (h *CSharpHandler) emitConstructor(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["ctor.name"].Text
	def := m.Captures["ctor.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaIsConstructor: true, basetypes.MetaVisibility: declarations.MemberVisibility(def.Node, container, src)}
	stampCSharpDeclaration(meta, m.Captures["ctor.name"].Node)
	stampCSharpFunctionShape(def.Node, src, meta)
	id := csAddMemberNode(em, csharpMemberSpec{name: name, kind: basetypes.KindMethod, declaration: def.Node, argCount: csharpParameterArity(def.Node, src), meta: meta, typeName: className})
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, basetypes.SourceLineFromZeroBased(def.StartLine), em)
}

func (h *CSharpHandler) emitField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["field.name"].Text
	def := m.Captures["field.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaVisibility: declarations.MemberVisibility(def.Node, container, src)}
	if isStaticMember(m.Captures["field.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	for i := 0; i < int(def.Node.NamedChildCount()); i++ {
		declaration := def.Node.NamedChild(i)
		if declaration == nil || declaration.Type() != "variable_declaration" {
			continue
		}
		if typeNode := declaration.ChildByFieldName("type"); typeNode != nil {
			if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
				meta[basetypes.MetaFieldType] = typeName
			}
		}
		break
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	id := csAddMemberNode(em, csharpMemberSpec{name: name, kind: basetypes.KindField, declaration: def.Node, meta: meta, typeName: className})
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *CSharpHandler) emitProperty(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["prop.name"].Text
	def := m.Captures["prop.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaVisibility: declarations.MemberVisibility(def.Node, container, src)}
	if isStaticMember(m.Captures["prop.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	id := csAddMemberNode(em, csharpMemberSpec{name: name, kind: basetypes.KindField, declaration: def.Node, meta: meta, typeName: className})
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

// emitLocalVariable emits local variables declared as KindVariable nodes
// Reference Go emitVar: Generating KindVariable nodes + EdgeDefines (from file nodes)
func (h *CSharpHandler) emitLocalVariable(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	nameCap := m.Captures["lvar.name"]
	def := m.Captures["lvar.def"]
	if nameCap == nil || nameCap.Text == "" || def == nil {
		return
	}
	name := nameCap.Text
	meta := map[string]any{}
	stampCSharpDeclaration(meta, nameCap.Node)
	if typeCap := m.Captures["lvar.type"]; typeCap != nil && typeCap.Text != "" {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(typeCap.Text)
	}
	nodeAuto219 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindVariable, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto219)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto219.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *CSharpHandler) emitUsing(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["using.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseCSharpUsing(def.Node.Content(src))
	if info.global {
		em.SetFileMeta(basetypes.MetaGlobalLexicalBoundary, true)
	}
	if info.path == "" {
		return
	}
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	line := basetypes.SourceLineFromZeroBased(def.StartLine)
	localName := info.alias
	if localName == "" {
		localName = info.importedName
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: info.path, ImportPath: info.path, LocalName: localName, ImportedName: info.importedName,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageCSharp, info.path, info.importedName, basetypes.ImportBindingKindNamed),
		StartLine: line, StartCol: def.StartCol,
		BindingKind: basetypes.ImportBindingKindNamed, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin: basetypes.OriginASTResolved, ModuleClass: info.source,
	})
}

func (h *CSharpHandler) emitContainerTypeRelations(node *sitter.Node, src []byte, fromID string, kind string, em *tsemitter.NodeEmitter) {
	baseList := node.ChildByFieldName("base_list")
	if baseList == nil {
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "base_list" {
				baseList = child
				break
			}
		}
	}
	if baseList == nil {
		return
	}
	var names []string
	for index := 0; index < int(baseList.NamedChildCount()); index++ {
		child := baseList.NamedChild(index)
		if child == nil {
			continue
		}
		name := normalizeCSharpTypeName(child.Content(src))
		if name != "" {
			names = append(names, name)
		}
	}
	for index, name := range names {
		edgeKind := basetypes.EdgeImplements
		if kind == "iface" || index == 0 {
			edgeKind = basetypes.EdgeExtends
		}
		toKind := basetypes.KindType
		if kind == "iface" || edgeKind == basetypes.EdgeImplements {
			toKind = basetypes.KindInterface
		}
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageCSharp, NodeKind: toKind, IsResolved: false}
		meta := map[string]any(nil)
		if edgeKind == basetypes.EdgeImplements {
			meta = basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl)
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fromID, To: toNode, Kind: edgeKind, Line: int(baseList.StartPoint().Row) + 1, Meta: meta,
		}))
	}
}
