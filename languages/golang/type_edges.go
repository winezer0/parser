package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type goDeclaredTypeContext struct {
	src      []byte
	imports  map[string]string
	filePath string
	em       *tsemitter.NodeEmitter
}

// goDeclaredTypeRef converts one supported Go AST type into the shared contract.
func (h *GoHandler) goDeclaredTypeRef(typeNode *sitter.Node, ctx goDeclaredTypeContext) (basetypes.DeclaredTypeRef, bool) {
	targetNode, pointerDepth := goNamedParamType(typeNode)
	if targetNode == nil {
		return basetypes.DeclaredTypeRef{}, false
	}
	rawType := typeNode.Content(ctx.src)
	typeName := canonicalizeGoTypeRef(targetNode.Content(ctx.src))
	if typeName == "" || rawType == "" {
		return basetypes.DeclaredTypeRef{}, false
	}
	alias, qualifiedName := splitGoQualifiedType(targetNode.Content(ctx.src))
	if qualifiedName != "" {
		typeName = qualifiedName
	}
	pkgName := alias
	if importPath := ctx.imports[alias]; importPath != "" {
		pkgName = importPath
	}
	toNode := h.resolveTypeToNode(typeName, pkgName, paramTypeLookupFile(alias, ctx.filePath), ctx.em)
	shape := basetypes.DeclaredTypeShapeNamed
	modifiers := []string(nil)
	if targetNode.Type() == "generic_type" {
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	if pointerDepth > 0 {
		shape = basetypes.DeclaredTypeShapeDecoratedNamed
		modifiers = []string{"pointer"}
	}
	classification := goTypeEdgeClassification(pkgName, toNode)
	reason := basetypes.TypeDecisionNone
	if classification.State == basetypes.ResolutionUnresolved {
		reason = basetypes.TypeDecisionUnresolvedTarget
	}
	return basetypes.DeclaredTypeRef{
		Raw: rawType, Target: toNode, Classification: classification,
		Shape: shape, Modifiers: modifiers, PointerDepth: pointerDepth,
		Annotation: basetypes.TypeAnnotationExplicit,
		Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageGo},
		EmitEdge:   true, Reason: reason,
	}, true
}

// emitGoDeclaredTypeEdge emits one validated Go declaration type relation.
func (h *GoHandler) emitGoDeclaredTypeEdge(from string, kind basetypes.EdgeKind, typeNode *sitter.Node, ctx goDeclaredTypeContext, line int, returnPosition *int) {
	ref, ok := h.goDeclaredTypeRef(typeNode, ctx)
	if !ok {
		ref = goSuppressedDeclaredTypeRef(typeNode, ctx.src)
		declare.MustEmitDeclaredTypeEdge(ctx.em, declare.DeclaredTypeEdgeSpec{
			From: from, Kind: kind, Ref: ref, SourceNode: typeNode,
			Line: line, ReturnPosition: returnPosition, Origin: basetypes.OriginASTInferred,
		})
		_, err := declare.EmitDeclaredTypeReferences(ctx.em, declare.DeclaredTypeReferenceSpec{
			From: from, Names: goCompositeTypeNames(typeNode, ctx.src), Raw: typeNode.Content(ctx.src),
			Language: basetypes.LanguageGo, SourceFile: ctx.filePath, SourceNode: typeNode, Line: line,
		})
		if err != nil {
			panic(err)
		}
		return
	}
	declare.MustEmitDeclaredTypeEdge(ctx.em, declare.DeclaredTypeEdgeSpec{
		From: from, Kind: kind, Ref: ref, SourceNode: typeNode,
		Line: line, ReturnPosition: returnPosition, Origin: basetypes.OriginASTInferred,
	})
}

func goSuppressedDeclaredTypeRef(typeNode *sitter.Node, src []byte) basetypes.DeclaredTypeRef {
	shape := basetypes.DeclaredTypeShapeUnknown
	if typeNode != nil {
		switch typeNode.Type() {
		case "slice_type", "array_type", "map_type", "channel_type":
			shape = basetypes.DeclaredTypeShapeAnonymousContainer
		case "function_type":
			shape = basetypes.DeclaredTypeShapeFunction
		case "struct_type", "interface_type":
			shape = basetypes.DeclaredTypeShapeAnonymousComposite
		}
	}
	raw := ""
	if typeNode != nil {
		raw = typeNode.Content(src)
	}
	return basetypes.DeclaredTypeRef{
		Raw: raw, Shape: shape, Annotation: basetypes.TypeAnnotationComposite,
		Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageGo},
		Reason:   basetypes.TypeDecisionCompositeType,
	}
}

func goCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	if node.Type() == "type_identifier" || node.Type() == "qualified_type" || node.Type() == "generic_type" {
		return []string{canonicalizeGoTypeRef(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for i := 0; i < int(node.NamedChildCount()); i++ {
		names = append(names, goCompositeTypeNames(node.NamedChild(i), src)...)
	}
	return names
}

// resolveTypeToNode constructs a type reference ToNode, giving priority to matching the resolved node of the current file.
// When referring to the same file, try to use the exact node ID (including the complete file location), and fall back to the constructor for cross-file/unknown types.
func (h *GoHandler) resolveTypeToNode(typeName, pkg, filePath string, em *tsemitter.NodeEmitter) basetypes.ToNode {
	if filePath != "" {
		nodes := em.Result.Nodes
		if em.Result.FileFactIndex != nil {
			nodes = em.Result.FileFactIndex.TypesNamed(typeName)
		}
		for _, n := range nodes {
			if n.Kind == basetypes.KindType && n.Name == typeName && n.FilePath == filePath {
				return basetypes.ToNode{ID: n.ID, IsResolved: true}
			}
		}
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
	if pkg != "" {
		toNode.PkgName = pkg
	}
	return toNode
}

// emitTypeRefEdge emit type reference edge (using ToNode)
func (h *GoHandler) emitTypeRefEdge(callerID string, ref goDeferredTypeRef, filePath string, em *tsemitter.NodeEmitter) {
	toNode := h.resolveTypeToNode(ref.typeName, ref.pkg, filePath, em)
	meta := map[string]any(nil)
	if ref.kind == basetypes.EdgeReferences {
		meta = map[string]any{basetypes.MetaRefContext: basetypes.RefContextType}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: ref.kind, Line: ref.line, SourceNode: ref.node, Meta: meta, Classification: goTypeEdgeClassification(ref.pkg, toNode), Origin: basetypes.OriginASTInferred})

	em.Result.AddEdge(edge)
}

// emitGoTypedAsEdge emits a declaration-to-type binding for a concrete Go type.
func (h *GoHandler) emitGoTypedAsEdge(sourceID, rawType, filePath string, line int, imports map[string]string, em *tsemitter.NodeEmitter) {
	alias, qualifiedName := splitGoQualifiedType(rawType)
	typeName := canonicalizeGoTypeRef(rawType)
	if qualifiedName != "" {
		typeName = qualifiedName
	}
	if sourceID == "" || typeName == "" {
		return
	}
	pkgName := alias
	if importPath := imports[alias]; importPath != "" {
		pkgName = importPath
	}
	toNode := h.resolveTypeToNode(typeName, pkgName, paramTypeLookupFile(alias, filePath), em)
	ref := basetypes.DeclaredTypeRef{
		Raw: typeName, Target: toNode, Classification: basetypes.UnresolvedTargetClassification(),
		Shape: basetypes.DeclaredTypeShapeNamed, Annotation: basetypes.TypeAnnotationExplicit,
		Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageGo},
		EmitEdge: true, Reason: basetypes.TypeDecisionUnresolvedTarget,
	}
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: sourceID, Kind: basetypes.EdgeTypedAs, Ref: ref,
		Line: line, Origin: basetypes.OriginASTInferred,
	})
}

// isGoDirectNamedType reports whether a type node names a single concrete type.
func isGoDirectNamedType(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	if node.Type() == "type_identifier" || node.Type() == "qualified_type" || node.Type() == "generic_type" {
		return true
	}
	if node.Type() != "pointer_type" {
		return false
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && (child.Type() == "type_identifier" || child.Type() == "qualified_type" || child.Type() == "generic_type") {
			return true
		}
	}
	return false
}

// emitInstantiatesEdge emits instantiated edges (using ToNode)
func (h *GoHandler) emitInstantiatesEdge(callerID string, ref goDeferredTypeRef, filePath string, em *tsemitter.NodeEmitter) {
	toNode := h.resolveTypeToNode(ref.typeName, ref.pkg, filePath, em)
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeInstantiates, Line: ref.line, SourceNode: ref.node, Classification: goTypeEdgeClassification(ref.pkg, toNode)})

	em.Result.AddEdge(edge)
}

// emitValueRefEdge emit value reference edge (using ToNode)
// Automatically fill in receiver_type based on tenv when meta is empty
func (h *GoHandler) emitValueRefEdge(callerID string, value goDeferredValueSel, meta map[string]any, em *tsemitter.NodeEmitter) {
	toNode := basetypes.ToNode{
		Name:     value.field,
		NodeKind: basetypes.KindField,
	}
	if meta == nil {
		meta = map[string]any{}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: value.kind, Line: value.line, SourceCol: value.col, SourceNode: value.node, Meta: meta, Classification: basetypes.TargetClassification{ModuleClass: basetypes.ModuleLocalProject}})

	em.Result.AddEdge(edge)
}

// resolveReceiverType Find receiver type from tenv
func resolveReceiverType(receiver string, tenv typeEnv) string {
	if tenv == nil || receiver == "" {
		return ""
	}
	if t, ok := tenv[receiver]; ok {
		return t
	}
	return ""
}

// resolveReceiverTypeWithParams first searches from paramsByFunc (method parameters/receiver),
// Then search from tenv (file-level variable)
func resolveReceiverTypeWithParams(receiver string, tenv typeEnv, paramsByFunc map[string]typeEnv, callerID string) string {
	if receiver == "" {
		return ""
	}
	// Check method parameters/receiver first
	if callerID != "" {
		if scope, ok := paramsByFunc[callerID]; ok {
			if t, ok := scope[receiver]; ok {
				return t
			}
		}
	}
	// Check file-level tenv again
	return resolveReceiverType(receiver, tenv)
}

func goTypeEdgeClassification(pkg string, toNode basetypes.ToNode) basetypes.TargetClassification {
	if toNode.IsResolved {
		return basetypes.TargetClassification{State: basetypes.ResolutionResolved}
	}
	if stdlib.IsStdLib(basetypes.LanguageGo, pkg) {
		return basetypes.TargetClassification{
			ModuleClass: basetypes.ModuleStandardLibrary, State: basetypes.ResolutionExternal,
			Relation: basetypes.RelationExternalModule, Evidence: basetypes.EvidenceExplicitImport,
		}
	}
	if pkg != "" {
		return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
	}
	return basetypes.UnresolvedTargetClassification()
}
