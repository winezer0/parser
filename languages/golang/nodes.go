package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction emits a function with its complete captured declaration range.
func (h *GoHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	baseID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindFunction,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	id, ok := disambiguateID(em.Seen, baseID, basetypes.SourceLineFromZeroBased(def.StartLine))
	if !ok {
		return
	}
	var argCount *basetypes.ArityRange
	if pc, ok := m.Captures["func.params"]; ok && pc != nil {
		argCount = arity.CountGoParameters(pc.Node)
		if names := extractGoParamNames(pc.Node, src); len(names) > 0 {
			paramNamesByFunc[id] = names
		}
	}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindFunction, Name: name,
		StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		StartCol: def.StartCol, EndCol: def.EndCol,
		Language: basetypes.LanguageGo, ArgCount: argCount, Meta: make(map[string]any),
	})
	node.Meta[basetypes.MetaSignature] = buildFuncSignature(name, m.Captures["func.params"], m.Captures["func.result"])
	nameNode := m.Captures["func.name"].Node
	if nameNode != nil {
		position := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(nameNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column)}
		node.Meta[basetypes.MetaLexicalDeclaration] = position.Identity()
	}
	if paramsCap, ok := m.Captures["func.params"]; ok && paramsCap != nil {
		if scope := extractGoParamTypes(paramsCap.Node, src); len(scope) > 0 {
			paramsByFunc[id] = scope
		}
	}
	if resultCap, ok := m.Captures["func.result"]; ok && resultCap.Text != "" {
		if rt := normalizeGoTypeName(resultCap.Text); rt != "" {
			node.Meta[basetypes.MetaReturnType] = rt
		}
	}
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	h.scanGoPragmas(src, def.StartLine, node)
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
	}))
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["func.result"], em.FilePath, em)
	h.emitGoFunctionShape(id, def.Node, m.Captures["func.params"], m.Captures["func.result"], src, em, basetypes.SourceLineFromZeroBased(def.StartLine), imports)
}

// emitMethod emit method node
// emitMethod emit method node
func (h *GoHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	info, ok := goMethodInfoFromMatch(m, em, src, paramNamesByFunc)
	if !ok {
		return
	}
	node := h.buildGoMethodNode(info, m, src, em)
	recordGoMethodParamTypes(info, m, src, paramsByFunc)
	em.Result.AddNode(node)
	h.emitGoMethodMemberOf(info, em, src)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: info.id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(info.def.StartLine),
	}))
	if tparams := goTypeParamNames(info.def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["method.result"], em.FilePath, em)
	h.emitGoFunctionShape(info.id, info.def.Node, m.Captures["method.params"], m.Captures["method.result"],
		src, em, basetypes.SourceLineFromZeroBased(info.def.StartLine), imports)
}

// goMethodInfo holds structured information required for Go method emission
type goMethodInfo struct {
	name         string
	def          *prequery.CapturedNode
	recvName     string
	recvType     string
	recvTypeFull string
	recvIsPtr    bool
	id           string
	argCount     *basetypes.ArityRange
}

// goMethodInfoFromMatch extracts Go method basic information from query matching results
func goMethodInfoFromMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, paramNamesByFunc map[string]map[string]bool) (goMethodInfo, bool) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	receiver := captureText(m.Captures["method.receiver"])
	recvType := extractReceiverType(receiver)
	info := goMethodInfo{
		name:         name,
		def:          def,
		recvName:     extractReceiverName(receiver),
		recvType:     recvType,
		recvTypeFull: recvType,
		recvIsPtr:    receiverIsPtr(receiver),
	}
	// Construct a complete receiver type (including pointer notation), only for signature display
	if info.recvIsPtr {
		info.recvTypeFull = "*" + recvType
	}
	baseID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindMethod,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			TypeName:   recvType,
			IsResolved: true,
		})

	id, ok := disambiguateID(em.Seen, baseID, basetypes.SourceLineFromZeroBased(def.StartLine))
	if !ok {
		return goMethodInfo{}, false
	}
	info.id = id
	info.argCount = goMethodArgCount(m, src, id, paramNamesByFunc)
	return info, true
}

// goMethodArgCount extracts the number of method parameters and records the parameter names
func goMethodArgCount(m prequery.QueryResult, src []byte, id string, paramNamesByFunc map[string]map[string]bool) *basetypes.ArityRange {
	pc, ok := m.Captures["method.params"]
	if !ok || pc == nil {
		return nil
	}
	argCount := arity.CountGoParameters(pc.Node)
	if names := extractGoParamNames(pc.Node, src); len(names) > 0 {
		paramNamesByFunc[id] = names
	}
	return argCount
}

// buildGoMethodNode constructs a Go method node and supplements node-level metadata
func (h *GoHandler) buildGoMethodNode(info goMethodInfo, m prequery.QueryResult, src []byte, em *tsemitter.NodeEmitter) *basetypes.Node {
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: info.id, Kind: basetypes.KindMethod, Name: info.name, TypeName: info.recvType,
		StartLine: basetypes.SourceLineFromZeroBased(info.def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(info.def.EndLine),
		StartCol: info.def.StartCol, EndCol: info.def.EndCol,
		Language: basetypes.LanguageGo, ArgCount: info.argCount,
		Meta: map[string]any{
			basetypes.MetaReceiver:        info.recvType,
			basetypes.MetaReceiverBinding: basetypes.CallReceiverBound,
			basetypes.MetaRecvName:        info.recvName,
			basetypes.MetaSignature:       buildMethodSignature(info.recvTypeFull, info.name, m.Captures["method.params"], m.Captures["method.result"]),
			basetypes.MetaVisibility:      VisibilityByCase(info.name),
			basetypes.MetaRecvIsPtr:       info.recvIsPtr,
		},
	})
	enrichGoMethodNode(node, info, m, src)
	h.scanGoPragmas(src, info.def.StartLine, node)
	return node
}

// enrichGoMethodNode enriches return types, documentation and complexity metrics
func enrichGoMethodNode(node *basetypes.Node, info goMethodInfo, m prequery.QueryResult, src []byte) {
	if resultCap, ok := m.Captures["method.result"]; ok && resultCap.Text != "" {
		if rt := normalizeGoTypeName(resultCap.Text); rt != "" {
			node.Meta[basetypes.MetaReturnType] = rt
		}
	}
	if doc := ExtractDocAbove(src, info.def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
}

// recordGoMethodParamTypes records the method parameter type environment and maintains the original receiver override behavior
func recordGoMethodParamTypes(info goMethodInfo, m prequery.QueryResult, src []byte, paramsByFunc map[string]typeEnv) {
	if paramsCap, ok := m.Captures["method.params"]; ok && paramsCap != nil {
		if scope := extractGoParamTypes(paramsCap.Node, src); len(scope) > 0 {
			paramsByFunc[info.id] = scope
		}
	}
	if info.recvName != "" {
		paramsByFunc[info.id] = map[string]string{info.recvName: info.recvType}
	}
}

// emitGoMethodMemberOf emits a method to the member_of side of the receiver type
func (h *GoHandler) emitGoMethodMemberOf(info goMethodInfo, em *tsemitter.NodeEmitter, src []byte) {
	// Find the type definition node through AST, generate resolved ownerID and emit EdgeMemberOf
	if em.Root == nil || info.recvType == "" {
		return
	}
	if _, line, col, kind := findGoTypeNodeInAST(em.Root, info.recvType, src); kind != "" {
		resolvedOwnerID :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       info.recvType,
				NodeKind:   kind,
				StartLine:  line + 1,
				StartCol:   col,
				PkgName:    em.PkgName,
				IsResolved: true,
			})

		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: info.id, To: basetypes.ToNode{ID: resolvedOwnerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(info.def.StartLine),
		}))
	}
}

// emitTypeDecl handles the generic type X <body> form
// emitVar emit variable node
func (h *GoHandler) emitVar(m prequery.QueryResult, em *tsemitter.NodeEmitter, tenv typeEnv, src []byte, imports map[string]string) {
	nameCap := m.Captures["var.name"]
	def := m.Captures["var.def"]
	if nameCap == nil || def == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	name := nameCap.Text
	inferredType := ""
	if valueCap, ok := m.Captures["var.value"]; ok && valueCap.Node != nil {
		inferredType = inferTypeFromGoExprWithContext(valueCap.Node, src, tenv, imports)
		if inferredType != "" {
			tenv[name] = inferredType
		}
	}
	if typeCap, ok := m.Captures["var.type"]; ok && typeCap.Text != "" {
		if typeName := normalizeGoTypeName(typeCap.Text); typeName != "" {
			tenv[name] = typeName
		}
	}
	if !isGoPackageVarSpec(def.Node) {
		return
	}
	startLine, endLine := basetypes.SourceLineFromZeroBased(def.StartLine), basetypes.SourceLineFromZeroBased(def.EndLine)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindVariable, Name: name, StartLine: startLine, StartCol: nameCap.StartCol, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)},
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine,
	}))
	if typeCap, ok := m.Captures["var.type"]; ok && isGoDirectNamedType(typeCap.Node) {
		h.emitGoTypedAsEdge(node.ID, typeCap.Text, em.FilePath, startLine, imports, em)
	}
	if typeCap := m.Captures["var.type"]; typeCap != nil && typeCap.Node != nil && typeCap.Node.Type() == "struct_type" {
		h.emitAnonymousVariableStruct(node, typeCap.Node, src, em)
	}
	if _, hasDeclaredType := m.Captures["var.type"]; inferredType != "" && !hasDeclaredType {
		h.emitGoTypedAsEdge(node.ID, inferredType, em.FilePath, startLine, imports, em)
	}
}

// isGoPackageVarSpec distinguishes package declarations from function-local var statements.
func isGoPackageVarSpec(node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "function_declaration", "method_declaration", "func_literal":
			return false
		case "source_file":
			return true
		}
	}
	return false
}

// emitConst emits constant nodes
// emitConst emits constant nodes
func (h *GoHandler) emitConst(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	nameCap := m.Captures["const.name"]
	def := m.Captures["const.def"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	name := nameCap.Text
	kind := basetypes.KindConstant
	if def != nil && def.Node != nil && containsGoIotaBlock(def.Text) {
		kind = basetypes.KindEnumMember
	}
	// Use the exact line number of the const_spec node (instead of the entire scope of the const_declaration block)
	startLine, endLine := basetypes.SourceLineFromZeroBased(def.StartLine), basetypes.SourceLineFromZeroBased(def.EndLine)
	if constSpec := nameCap.Node.Parent(); constSpec != nil && constSpec.Type() == "const_spec" {
		startLine = int(constSpec.StartPoint().Row) + 1
		endLine = int(constSpec.EndPoint().Row) + 1
	}
	meta := map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: kind, Name: name, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine),
	}))
	if kind != basetypes.KindEnumMember {
		if constSpec := nameCap.Node.Parent(); constSpec != nil {
			if typeNode := constSpec.ChildByFieldName("type"); isGoDirectNamedType(typeNode) {
				h.emitGoTypedAsEdge(node.ID, typeNode.Content(src), em.FilePath, startLine, nil, em)
			}
		}
	}
	// Extract a constant literal value (string, numeric value) or alias reference
	if lit, ok := goConstLiteralValue(def.Node, name, src); ok {
		constValue := &basetypes.ConstValue{NodeID: node.ID, FilePath: em.FilePath, Value: lit}
		em.Result.AddConstValue(constValue)
	} else if ref, ok := goConstRefName(def.Node, name, src); ok {
		value := ref
		if spec := nameCap.Node.Parent(); spec != nil && spec.Type() == "const_spec" {
			if literal, found := goResolveConstReference(spec, ref, src, map[uint32]bool{}); found {
				value = literal
			}
		}
		constValue := &basetypes.ConstValue{NodeID: node.ID, FilePath: em.FilePath, Value: value}
		em.Result.AddConstValue(constValue)
	}
}

// isExtendsNewtypeBody determines whether the declaration body should generate EdgeExtends edges
// buildMethodSignature constructor method signature string
func buildMethodSignature(recvType, name string, params, result *prequery.CapturedNode) string {
	sig := "func (" + recvType + ") " + name
	if params != nil {
		parameterList := stripNewlines(params.Text)
		if strings.HasPrefix(parameterList, "(") && strings.HasSuffix(parameterList, ")") {
			sig += parameterList
		} else {
			sig += "(" + parameterList + ")"
		}
	}
	if result != nil {
		sig += " " + stripNewlines(result.Text)
	}
	return sig
}

// captureText extracts the text of the captured node
// captureText extracts the text of the captured node
func captureText(c *prequery.CapturedNode) string {
	if c == nil {
		return "()"
	}
	return c.Text
}

// findGoTypeSpec finds the type_spec child node from the type_declaration node
// The type_parameters field is on type_spec, not type_declaration
