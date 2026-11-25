package rust

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction Emits Rust top-level function nodes
func (h *RustHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	// Methods in impl or trait bodies are emitted by their owners.
	if def.Node != nil && rustIsOwnedMethod(def.Node) {
		return
	}
	if !em.TryAdd(fmt.Sprintf("%s:%d:%d", name, def.StartLine, def.StartCol)) {
		return
	}
	meta, boundaries := rustCallableVisibilityMeta(def.Node, src)
	h.stampRustFunctionShape(def.Node, src, meta)
	nodeAuto25 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, AccessScopes: boundaries, AccessScopeState: basetypes.AccessScopeStateParsed, ArgCount: rustArgCount(def.Node)})
	em.Result.AddNode(nodeAuto25)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto25.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto25.ID
	h.emitRustFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	if tp := m.Captures["func.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
}

func (h *RustHandler) emitStruct(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	if !em.TryAdd(fmt.Sprintf("%s:%d:%d", name, def.StartLine, def.StartCol)) {
		return
	}
	meta := map[string]any{basetypes.MetaKind: basetypes.SubKindStruct}
	if paramsCap := m.Captures["struct.type_params"]; paramsCap != nil && paramsCap.Node != nil {
		var genericNames []string
		for i := 0; i < int(paramsCap.Node.NamedChildCount()); i++ {
			child := paramsCap.Node.NamedChild(i)
			if child == nil || child.Type() != "type_parameter" {
				continue
			}
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				if gName := strings.TrimSpace(nameNode.Content(src)); gName != "" {
					genericNames = append(genericNames, gName)
				}
			}
		}
		if len(genericNames) > 0 {
			meta[basetypes.MetaParams] = genericNames
		}
	}
	nodeAuto57 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto57)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto57.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	structID := nodeAuto57.ID
	// Emit generic param nodes
	if tp := m.Captures["struct.type_params"]; tp != nil {
		declare.EmitGenericParams(structID, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
}

func (h *RustHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(fmt.Sprintf("%s:%d:%d", name, def.StartLine, def.StartCol)) {
		return
	}
	nodeAuto70 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaKind: basetypes.SubKindEnum}, ArgCount: nil})
	em.Result.AddNode(nodeAuto70)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto70.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *RustHandler) emitTrait(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["trait.name"].Text
	def := m.Captures["trait.def"]
	if !em.TryAdd(fmt.Sprintf("%s:%d:%d", name, def.StartLine, def.StartCol)) {
		return
	}
	nodeAuto79 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindInterface, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto79)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto79.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	traitID := nodeAuto79.ID
	if tp := m.Captures["trait.type_params"]; tp != nil {
		declare.EmitGenericParams(traitID, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
	if def.Node == nil {
		return
	}
	body := def.Node.ChildByFieldName("body")
	if body == nil {
		return
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil || (child.Type() != "function_signature_item" && child.Type() != "function_item") {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		methodName := strings.TrimSpace(nameNode.Content(src))
		if methodName == "" {
			continue
		}
		ac := rustArgCount(child)
		methodID :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       methodName,
				NodeKind:   basetypes.KindMethod,
				StartLine:  int(child.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column),
				PkgName:    em.PkgName,
				TypeName:   name,
				ArgCount:   ac,
				IsResolved: true,
			})

		if !em.TryAddID(methodID) {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: name, basetypes.MetaImplTrait: name, basetypes.MetaVisibility: basetypes.VisibilityPublic}
		meta[basetypes.MetaReceiverBinding] = rustMethodReceiverBinding(child)
		h.stampRustFunctionShape(child, src, meta)
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: methodName, StartLine: int(child.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column), EndLine: int(child.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(child.EndPoint().Column), TypeName: name, Meta: meta, ArgCount: ac}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: methodID, To: basetypes.ToNode{ID: traitID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1}))
		h.emitRustFunctionShapeSubGraph(methodID, child, src, em, int(child.StartPoint().Row)+1)
		declare.EmitGenericParams(methodID, child.ChildByFieldName("type_parameters"), src, em, int(child.StartPoint().Row)+1, "type_parameter")
	}
}

func (h *RustHandler) emitImpl(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	root := em.Root
	def := m.Captures["impl.def"]
	if def == nil || def.Node == nil {
		return
	}
	typeName := resolveRustTypeForMembers(m.Captures["impl.type"].Text)
	if typeName == "" {
		return
	}
	// Joint lookup for type node (prefers emitted nodes, falls back to AST search or unresolved target)
	owner := findRustTypeOwnerID(em, root, typeName, src)
	ownerID := owner.ID
	traitCap := m.Captures["impl.trait"]
	traitName := ""
	if traitCap != nil {
		traitName = normalizeRustTypeName(traitCap.Text)
	}
	if traitName != "" && ownerID != "" {
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: basetypes.ToNode{Name: traitName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindInterface, IsResolved: false}, Kind: basetypes.EdgeImplements, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
		basetypes.SetRelationSubtype(edge, basetypes.RelationSubtypeInterfaceImpl)
		em.Result.AddEdge(edge)
	}
	implBody := def.Node.ChildByFieldName("body")
	if implBody == nil {
		return
	}
	for index := 0; index < int(implBody.NamedChildCount()); index++ {
		child := implBody.NamedChild(index)
		if child == nil || child.Type() != "function_item" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		ac := rustArgCount(child)
		methodID :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       name,
				NodeKind:   basetypes.KindMethod,
				StartLine:  int(child.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column),
				PkgName:    em.PkgName,
				TypeName:   typeName,
				ArgCount:   ac,
				IsResolved: true,
			})

		if !em.TryAddID(methodID) {
			continue
		}
		meta, boundaries := rustCallableVisibilityMeta(child, src)
		meta[basetypes.MetaReceiver] = typeName
		meta[basetypes.MetaReceiverBinding] = rustMethodReceiverBinding(child)
		if traitName != "" {
			meta[basetypes.MetaImplTrait] = traitName
		}
		h.stampRustFunctionShape(child, src, meta)
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: int(child.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column), EndLine: int(child.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(child.EndPoint().Column), TypeName: typeName, Meta: meta, AccessScopes: boundaries, AccessScopeState: basetypes.AccessScopeStateParsed, ArgCount: ac}))
		if ownerID != "" {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: methodID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1}))
		}
		h.emitRustFunctionShapeSubGraph(methodID, child, src, em, int(child.StartPoint().Row)+1)
		declare.EmitGenericParams(methodID, child.ChildByFieldName("type_parameters"), src, em, int(child.StartPoint().Row)+1, "type_parameter")
	}
}

func (h *RustHandler) emitVariant(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["variant.name"].Text
	def := m.Captures["variant.def"]
	if def == nil || def.Node == nil || name == "" {
		return
	}
	enumNode := def.Node.Parent()
	for enumNode != nil && enumNode.Type() != "enum_item" {
		enumNode = enumNode.Parent()
	}
	if enumNode == nil {
		return
	}
	enumNameNode := enumNode.ChildByFieldName("name")
	if enumNameNode == nil {
		return
	}
	enumName := strings.TrimSpace(enumNameNode.Content(src))
	if enumName == "" {
		return
	}
	variantID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindEnumMember,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			TypeName:   enumName,
			IsResolved: true,
		})

	enumID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       enumName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(enumNode.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(enumNode.StartPoint().Column),
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEnumMember, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: enumName, Meta: map[string]any{basetypes.MetaReceiver: enumName}, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: variantID, To: basetypes.ToNode{ID: enumID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *RustHandler) emitField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["field.name"].Text
	def := m.Captures["field.def"]
	if def == nil || def.Node == nil || name == "" {
		return
	}
	structNode := def.Node.Parent()
	for structNode != nil && structNode.Type() != "struct_item" {
		structNode = structNode.Parent()
	}
	if structNode == nil {
		return
	}
	structNameNode := structNode.ChildByFieldName("name")
	if structNameNode == nil {
		return
	}
	structName := strings.TrimSpace(structNameNode.Content(src))
	if structName == "" {
		return
	}
	fieldID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			TypeName:   structName,
			IsResolved: true,
		})

	structID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       structName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(structNode.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(structNode.StartPoint().Column),
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	meta := map[string]any{basetypes.MetaReceiver: structName}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := normalizeRustTypeName(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindField, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: structName, Meta: meta, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fieldID, To: basetypes.ToNode{ID: structID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *RustHandler) emitNamed(m prequery.QueryResult, kind string, em *tsemitter.NodeEmitter, src []byte) {
	var name string
	var def *prequery.CapturedNode
	if kind == "const" {
		name = m.Captures["const.name"].Text
		def = m.Captures["const.def"]
	} else {
		name = m.Captures["static.name"].Text
		def = m.Captures["static.def"]
	}
	if !em.TryAdd(fmt.Sprintf("%s:%d:%d", name, def.StartLine, def.StartCol)) {
		return
	}
	nodeKind := basetypes.KindConstant
	if kind == "static" {
		nodeKind = basetypes.KindVariable
	}
	nodeAuto306 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: nodeKind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto306)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto306.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto306.ID
	// Persist constant value to ConstValues
	if nodeKind == basetypes.KindConstant {
		if v, ok := rustConstLiteralValue(def.Node, src); ok {
			constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(constValue)
		}
	}
}

// rustIsOwnedMethod reports a direct trait or impl method, excluding nested functions.
func rustIsOwnedMethod(node *sitter.Node) bool {
	for p := node.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "impl_item", "trait_item":
			return true
		case "function_item", "closure_expression":
			return false
		case "source_file", "mod_item":
			return false
		}
	}
	return false
}

// rustConstLiteralValue Extracts string or numeric literal values from a Rust const_item
func rustConstLiteralValue(constItem *sitter.Node, src []byte) (string, bool) {
	if constItem == nil {
		return "", false
	}
	if val := constItem.ChildByFieldName("value"); val != nil {
		switch val.Type() {
		case "string_literal":
			return val.Content(src), true
		case "integer_literal":
			return val.Content(src), true
		case "float_literal":
			return val.Content(src), true
		case "boolean_literal":
			return val.Content(src), true
		case "char_literal":
			return val.Content(src), true
		}
	}
	return "", false
}
