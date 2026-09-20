package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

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
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil {
			continue
		}
		nameNode := param.ChildByFieldName("name")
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
	paramsNode := declNode.ChildByFieldName("parameters")
	if paramsNode == nil {
		// Parameterless methods that can still emit return type edges
		if ret := csharpReturnType(declNode, src); ret != "" {
			position := 0
			ref := csharpDeclaredTypeRef(ret)
			typeNode := declNode.ChildByFieldName("returns")
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref, SourceFile: filePath, Line: declLine, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
			emitCSharpCompositeTypeReferences(ownerID, ref, typeNode, src, em, declLine)
		}
		return
	}
	pos := 0
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil {
			continue
		}
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		startCol := basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column)
		publicPos := basetypes.ParameterIndexFromZeroBased(pos)
		paramID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: publicPos, FilePath: filePath, StartLine: startLine, StartCol: startCol, IsResolved: false})
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{
			ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: int(param.EndPoint().Row) + 1,
			StartCol: startCol, EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column),
			Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaPosition: publicPos},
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
	case "identifier", "qualified_name":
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
