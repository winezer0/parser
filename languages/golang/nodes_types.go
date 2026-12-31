package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitTypeDecl handles the generic type X <body> form
func (h *GoHandler) emitTypeDecl(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, seen map[string]bool, imports map[string]string) *basetypes.Node {
	name := m.Captures["typedef.name"].Text
	if seen[name] {
		return nil
	}
	seen[name] = true
	def := m.Captures["typedef.def"]
	body := m.Captures["typedef.body"]

	isStruct := false
	isInterface := false
	kind := basetypes.KindType
	meta := map[string]any{}
	if body != nil && body.Node != nil && body.Node.Type() == "interface_type" {
		kind = basetypes.KindInterface
		meta[basetypes.MetaMethods] = extractInterfaceMethods(body.Node, src)
		isInterface = true
	} else {
		if body != nil && body.Node != nil && body.Node.Type() == "struct_type" {
			isStruct = true
		}
	}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: kind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageGo, Meta: meta,
	})
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	// The type_parameters field is located on the type_spec node, type_declaration itself does not have this field
	typeSpecNode := findGoTypeSpec(def.Node)
	if typeSpecNode != nil {
		if tparams := goTypeParamNames(typeSpecNode, src); len(tparams) > 0 {
			node.Meta[basetypes.MetaTypeParams] = tparams
			h.emitGoGenericParamNodes(node.ID, typeSpecNode, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
		}
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
	}))
	if isStruct {
		h.emitGoStructFields(body.Node, src, node.ID, name, em.FileID, em)
		h.detectGoORMModel(body.Node, src, node.ID, name, em)
	}
	if isInterface {
		h.emitGoInterfaceMethods(body.Node, node, src, imports, em)
	}
	// Interface embedded edges (using ToNode)
	if isInterface {
		for _, embed := range extractEmbeddedInterfaceTypes(body.Node, src) {
			alias, target := splitGoQualifiedType(embed)
			if target == "" {
				target = embed
			}
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, PkgName: alias, Language: basetypes.LanguageGo, IsResolved: false}
			edgeComposes := em.Edge(tsemitter.EdgeSpec{
				From: node.ID, To: toNode, Kind: basetypes.EdgeComposes, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
				Origin: basetypes.OriginASTInferred,
				Meta: map[string]any{
					basetypes.MetaCompositionKind: basetypes.CompositionKindEmbedded,
					basetypes.MetaPromotesMethods: true,
					basetypes.MetaEmbeddedPointer: false,
				}, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
			})
			em.Result.AddEdge(edgeComposes)
		}
	}
	// Newtype inherits edges (using ToNode)
	if !isStruct && body != nil && body.Node != nil {
		if isExtendsNewtypeBody(body.Node.Type()) {
			if target := canonicalizeGoTypeRef(body.Text); target != "" {
				toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageGo, IsResolved: false}
				em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
					From: node.ID, To: toNode, Kind: basetypes.EdgeExtends, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
					Origin: basetypes.OriginASTInferred, Classification: basetypes.

						// emitTypeAlias ​​handles type aliases type X = Y
						// emitTypeAlias ​​handles type aliases type X = Y
						TargetClassification{State: basetypes.ResolutionUnresolved},
				}))
			}
		}
	}
	return node
}

// emitGoInterfaceMethods records direct interface method declarations as callable graph nodes.
func (h *GoHandler) emitGoInterfaceMethods(body *sitter.Node, owner *basetypes.Node, src []byte, imports map[string]string, em *tsemitter.NodeEmitter) {
	for index := 0; index < int(body.NamedChildCount()); index++ {
		declaration := body.NamedChild(index)
		if declaration == nil || declaration.Type() != "method_elem" && declaration.Type() != "method_spec" {
			continue
		}
		name := goInterfaceMethodNameNode(declaration)
		if name == nil || name.Content(src) == "" {
			continue
		}
		params := capturedGoInterfaceNode(declaration.ChildByFieldName("parameters"), src)
		results := capturedGoInterfaceNode(declaration.ChildByFieldName("result"), src)
		var paramList *sitter.Node
		if params != nil {
			paramList = params.Node
		}
		line := basetypes.SourceLineFromTreeSitterRow(name.StartPoint().Row)
		column := basetypes.SourceColumnFromTreeSitterColumn(name.StartPoint().Column)
		methodName := name.Content(src)
		method := em.Node(tsemitter.NodeSpec{
			OwnedByCurrentModule: true,
			Kind:                 basetypes.KindMethod,
			Name:                 methodName,
			TypeName:             owner.Name,
			StartLine:            line,
			StartCol:             column,
			EndLine:              basetypes.SourceLineFromTreeSitterRow(declaration.EndPoint().Row),
			EndCol:               basetypes.SourceColumnFromTreeSitterColumn(declaration.EndPoint().Column),
			Language:             basetypes.LanguageGo,
			ArgCount:             arity.CountGoParameters(paramList),
			Meta: map[string]any{
				basetypes.MetaSignature:  "func (" + owner.Name + ") " + stripNewlines(declaration.Content(src)),
				basetypes.MetaVisibility: VisibilityByCase(methodName),
			},
		})
		em.Result.AddNode(method)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: basetypes.ToNode{ID: method.ID, IsResolved: true}, Kind: basetypes.EdgeDefines,
			Line: line, SourceNode: declaration,
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: method.ID, To: basetypes.ToNode{ID: owner.ID, IsResolved: true}, Kind: basetypes.EdgeMemberOf,
			Line: line, SourceNode: declaration,
		}))
		h.emitGoFunctionShape(method.ID, declaration, params, results, src, em, line, imports)
	}
}

// goInterfaceMethodNameNode returns the direct method name without walking embedded types.
func goInterfaceMethodNameNode(declaration *sitter.Node) *sitter.Node {
	for index := 0; index < int(declaration.NamedChildCount()); index++ {
		child := declaration.NamedChild(index)
		if child != nil && child.Type() == "field_identifier" {
			return child
		}
	}
	return nil
}

// capturedGoInterfaceNode adapts a syntax child to the shared Go signature helpers.
func capturedGoInterfaceNode(node *sitter.Node, src []byte) *prequery.CapturedNode {
	if node == nil {
		return nil
	}
	return &prequery.CapturedNode{
		Text: node.Content(src), StartLine: int(node.StartPoint().Row), EndLine: int(node.EndPoint().Row),
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		EndCol:   basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), Node: node,
	}
}

func (h *GoHandler) emitTypeAlias(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, seen map[string]bool) {
	name := m.Captures["alias.name"].Text
	if seen[name] {
		return
	}
	seen[name] = true
	def := m.Captures["alias.def"]
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaTypeAlias: true},
	})
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
		h.emitGoGenericParamNodes(node.ID, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
	}))
	// Type alias edge (using ToNode)
	if aliasType, ok := m.Captures["alias.type"]; ok && aliasType != nil {
		if target := canonicalizeGoTypeRef(aliasType.Text); target != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageGo, IsResolved: false}
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: node.ID, To: toNode, Kind: basetypes.EdgeAliases, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
				Origin: basetypes.OriginASTInferred, Classification: basetypes.

					// emitVar emit variable node
					// isExtendsNewtypeBody determines whether the declaration body should generate EdgeExtends edges
					TargetClassification{State: basetypes.ResolutionUnresolved},
			}))
		}
	}
}

func isExtendsNewtypeBody(t string) bool {
	switch t {
	case "type_identifier", "qualified_type", "pointer_type",
		"slice_type", "array_type", "channel_type", "generic_type":
		return true
	}
	return false
}

// buildMethodSignature constructor method signature string
// findGoTypeSpec finds the type_spec child node from the type_declaration node
// The type_parameters field is on type_spec, not type_declaration
func findGoTypeSpec(declNode *sitter.Node) *sitter.Node {
	if declNode == nil {
		return nil
	}
	for i := 0; i < int(declNode.NamedChildCount()); i++ {
		c := declNode.NamedChild(i)
		if c != nil && c.Type() == "type_spec" {
			return c
		}
	}
	return nil
}
