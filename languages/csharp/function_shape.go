package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type csharpMethodIndex map[string]string

type csharpMethodInfo struct {
	id         string
	returnType string
}

type csharpMethodInfoIndex map[string]csharpMethodInfo

// hasCSharpModifier checks direct declaration modifiers without scanning nested bodies.
func hasCSharpModifier(node *sitter.Node, src []byte, modifier string) bool {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "modifier" && strings.TrimSpace(child.Content(src)) == modifier {
			return true
		}
	}
	return false
}

// stampCSharpExtensionReceiver preserves the implicit receiver separately from source arity.
func stampCSharpExtensionReceiver(node *sitter.Node, src []byte, meta map[string]any) {
	parameters := csharpParameterNodes(node)
	if len(parameters) == 0 {
		return
	}
	first := parameters[0]
	modifiers := strings.Fields(first.Content(src))
	if len(modifiers) > 0 && modifiers[0] == "this" {
		if typed := first.ChildByFieldName("type"); typed != nil && !typed.HasError() {
			meta[basetypes.MetaCSharpExtensionReceiver] = strings.TrimSpace(typed.Content(src))
		}
	}
}

// csharpArgumentArity rejects recovered argument syntax as exact overload evidence.
func csharpArgumentArity(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	arguments := node.ChildByFieldName("arguments")
	if arguments == nil || arguments.HasError() {
		return nil
	}
	return arity.CountArguments(arguments)
}

// csharpParameterNodes includes the terminal params entry stored directly on parameter_list.
func csharpParameterNodes(declaration *sitter.Node) []*sitter.Node {
	list := declaration.ChildByFieldName("parameters")
	if list == nil {
		return nil
	}
	if list.Type() == "implicit_parameter" {
		return []*sitter.Node{list}
	}
	var parameters []*sitter.Node
	for i := 0; i < int(list.NamedChildCount()); i++ {
		if child := list.NamedChild(i); child.Type() == "parameter" || child.Type() == "implicit_parameter" {
			parameters = append(parameters, child)
		}
	}
	if list.ChildByFieldName("name") != nil {
		parameters = append(parameters, list)
	}
	return parameters
}

// csharpParameterSource locates a terminal params entry at its own identifier.
func csharpParameterSource(parameter *sitter.Node) *sitter.Node {
	if parameter.Type() == "parameter_list" {
		return parameter.ChildByFieldName("name")
	}
	return parameter
}

// csharpParameterArity classifies ordinary parameters and the grammar's direct params name.
func csharpParameterArity(declaration *sitter.Node, src []byte) *basetypes.ArityRange {
	if parameters := declaration.ChildByFieldName("parameters"); parameters != nil && parameters.Type() == "implicit_parameter" {
		return basetypes.ArityPtr(basetypes.ExactArity(1))
	}
	return arity.CountFieldParameters(declaration, "parameters", src, func(node *sitter.Node, source []byte) arity.ParameterKind {
		if node.Type() == "identifier" {
			return arity.ParameterVariadic
		}
		if node.Type() == "implicit_parameter" {
			return arity.ParameterRequired
		}
		if node.Type() != "parameter" {
			return arity.ParameterIgnored
		}
		if strings.Contains(node.Content(source), "=") {
			return arity.ParameterOptional
		}
		return arity.ParameterRequired
	})
}

func buildCSharpMethodIndex(result *basetypes.ExtractionResult) csharpMethodIndex {
	index := make(csharpMethodIndex)
	if result == nil {
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		receiver := csharpMethodReceiver(node)
		if receiver == "" || node.Name == "" {
			continue
		}
		addCSharpMethodID(index, receiver, node.Name, node.ID)
	}
	return index
}

func addCSharpMethodID(index csharpMethodIndex, receiver, name, id string) {
	key := receiver + "::" + name
	existing, ok := index[key]
	if !ok {
		index[key] = id
		return
	}
	if existing != id {
		index[key] = ""
	}
}

func buildCSharpMethodInfoIndex(result *basetypes.ExtractionResult) csharpMethodInfoIndex {
	index := make(csharpMethodInfoIndex)
	if result == nil {
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		receiver := csharpMethodReceiver(node)
		if receiver == "" || node.Name == "" {
			continue
		}
		returnType, _ := node.Meta[basetypes.MetaReturnType].(string)
		addCSharpMethodInfo(index, receiver, node.Name, csharpMethodInfo{id: node.ID, returnType: normalizeCSharpTypeName(returnType)})
	}
	return index
}

func csharpMethodReceiver(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	if receiver, _ := node.Meta[basetypes.MetaReceiver].(string); receiver != "" {
		return receiver
	}
	return node.TypeName
}

func addCSharpMethodInfo(index csharpMethodInfoIndex, receiver, name string, info csharpMethodInfo) {
	key := receiver + "::" + name
	existing, ok := index[key]
	if !ok {
		index[key] = info
		return
	}
	if existing.id != info.id {
		index[key] = csharpMethodInfo{}
	}
}

// findCSharpMethodNodeIDForArity resolves a method only when one declaration accepts the call arity.
func findCSharpMethodNodeIDForArity(result *basetypes.ExtractionResult, receiver, name string, callArity *basetypes.ArityRange) string {
	if result == nil || receiver == "" || name == "" || callArity == nil {
		return ""
	}
	resolved := ""
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindMethod || node.Name != name || csharpMethodReceiver(node) != receiver || node.ArgCount == nil || !node.ArgCount.Intersects(*callArity) {
			continue
		}
		if resolved != "" && resolved != node.ID {
			return ""
		}
		resolved = node.ID
	}
	return resolved
}

func stampCSharpFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	meta[basetypes.MetaParams] = csharpParameterNames(node, src)
	if returnType := csharpReturnType(node, src); returnType != "" {
		meta[basetypes.MetaReturnType] = returnType
	}
}

func csharpParameterNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for _, param := range csharpParameterNodes(node) {
		nameNode := csharpParameterName(param)
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func csharpReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("returns")
	if typeNode == nil && node.Type() == "local_function_statement" {
		typeNode = node.ChildByFieldName("type")
	}
	if typeNode == nil {
		return ""
	}
	return normalizeCSharpTypeName(typeNode.Content(src))
}

// emitCSFunctionShapeSubGraph emits subgraph nodes and edges with the C# method signature:
// - KindParam node + EdgeParamOf (parameter → method/constructor)
// - EdgeTypedAs(parameter → parameter type)
// - EdgeReturns(method/constructor → return type)
//
// Runs independently with stampCSharpFunctionShape (metadata filling) without interfering with each other
func (h *CSharpHandler) emitCSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, em *tsemitter.NodeEmitter) {
	if declNode == nil {
		return
	}
	pos := 0
	for _, param := range csharpParameterNodes(declNode) {
		nameNode := csharpParameterName(param)
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		location := csharpParameterSource(param)
		startLine := int(location.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		startCol := basetypes.SourceColumnFromTreeSitterColumn(location.StartPoint().Column)
		publicPos := basetypes.ParameterIndexFromZeroBased(pos)
		paramID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: publicPos, FilePath: filePath, StartLine: startLine, StartCol: startCol, IsResolved: false})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: int(param.EndPoint().Row) + 1,
			StartCol: startCol, EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column),
			Language: basetypes.LanguageCSharp, Meta: csharpParameterMeta(nameNode, param, publicPos, src),
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: paramID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		// Extract parameter type declarations and emit the typed_as edge
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			ref := csharpDeclaredTypeRef(typeNode.Content(src))
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: paramID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: filePath, SourceNode: typeNode, Line: startLine, Origin: basetypes.OriginASTInferred})
			emitCSharpCompositeTypeReferences(paramID, ref, typeNode, src, em, startLine)
		}
		pos++
	}
	// Emit return type edge
	if ret := csharpReturnType(declNode, src); ret != "" {
		position := 0
		ref := csharpDeclaredTypeRef(ret)
		typeNode := declNode.ChildByFieldName("returns")
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref, SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
		emitCSharpCompositeTypeReferences(ownerID, ref, typeNode, src, em, declLine)
	}
}

func emitCSharpCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite || node == nil {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: csharpCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguageCSharp, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func csharpCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	if node.Type() == "tuple_element" && node.NamedChildCount() > 0 {
		return csharpCompositeTypeNames(node.NamedChild(0), src)
	}
	switch node.Type() {
	case "identifier", "qualified_name", "predefined_type":
		return []string{normalizeCSharpTypeName(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, csharpCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

func csharpDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageCSharp}
	if strings.Contains(raw, "|") || strings.HasSuffix(raw, "[]") || strings.HasPrefix(raw, "(") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := normalizeCSharpTypeName(strings.TrimSuffix(raw, "?"))
	shape := basetypes.DeclaredTypeShapeNamed
	var modifiers []string
	if strings.HasSuffix(raw, "?") {
		shape, modifiers = basetypes.DeclaredTypeShapeDecoratedNamed, []string{"nullable"}
	}
	if strings.Contains(raw, "<") {
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageCSharp}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Modifiers: modifiers, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: name != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

// emitCSharpGenericParams binds external where clauses to their declared parameters.
func emitCSharpGenericParams(owner string, declaration *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	var params *sitter.Node
	clauses := map[string]*sitter.Node{}
	for i := 0; i < int(declaration.NamedChildCount()); i++ {
		child := declaration.NamedChild(i)
		switch child.Type() {
		case "type_parameter_list":
			params = child
		case "type_parameter_constraints_clause":
			clauses[child.NamedChild(0).Content(src)] = child
		}
	}
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		name := param.ChildByFieldName("name")
		if name == nil {
			continue
		}
		clause := clauses[name.Content(src)]
		meta := map[string]any{}
		if clause != nil {
			_, bound, _ := strings.Cut(clause.Content(src), ":")
			meta[basetypes.MetaBound] = strings.TrimSpace(bound)
		}
		id := declare.EmitGenericParamNode(em, owner, tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Name: name.Content(src), Meta: meta,
			StartLine: basetypes.SourceLineFromTreeSitterRow(name.StartPoint().Row),
			EndLine:   basetypes.SourceLineFromTreeSitterRow(name.EndPoint().Row),
			StartCol:  basetypes.SourceColumnFromTreeSitterColumn(name.StartPoint().Column),
			EndCol:    basetypes.SourceColumnFromTreeSitterColumn(name.EndPoint().Column),
		})
		emitCSharpGenericBounds(id, clause, src, em)
	}
}

// emitCSharpGenericBounds projects only actual type constraints, not language keywords.
func emitCSharpGenericBounds(id string, clause *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if clause == nil {
		return
	}
	for i := 1; i < int(clause.NamedChildCount()); i++ {
		typeNode := clause.NamedChild(i).ChildByFieldName("type")
		if typeNode == nil {
			continue
		}
		raw := typeNode.Content(src)
		if raw == "notnull" || raw == "unmanaged" {
			continue
		}
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: id, Kind: basetypes.EdgeTypedAs, Ref: csharpDeclaredTypeRef(raw),
			SourceFile: em.FilePath, SourceNode: typeNode,
			Line: basetypes.SourceLineFromTreeSitterRow(typeNode.StartPoint().Row), Origin: basetypes.OriginASTInferred,
		})
	}
}
