package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaReturnChainEvidence links a receiver to the exact earlier invocation.
func javaReturnChainEvidence(object *sitter.Node, src []byte, result *basetypes.ExtractionResult, ownerID string) (string, string) {
	if object == nil || result == nil || ownerID == "" {
		return "", ""
	}
	switch object.Type() {
	case "field_access":
		site, path := javaReturnChainEvidence(object.ChildByFieldName("object"), src, result, ownerID)
		field := object.ChildByFieldName("field")
		if site == "" || field == nil {
			return "", ""
		}
		if path == "" {
			return site, field.Content(src)
		}
		return site, path + "." + field.Content(src)
	case "method_invocation":
		name := object.ChildByFieldName("name")
		if name == nil {
			return "", ""
		}
		line := int(object.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(object.StartPoint().Column)
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != ownerID || edge.Line != line || edge.SourceCol != col {
				continue
			}
			if result.EdgeTargetIdentity(edge).Name == name.Content(src) {
				site, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
				return site, ""
			}
		}
		probe := &basetypes.Edge{Kind: basetypes.EdgeCalls, SourceFile: result.EndpointIdentity(ownerID).FilePath, Line: line, SourceCol: col}
		basetypes.EnsureCallSiteIdentity(probe)
		site, _ := probe.Meta[basetypes.MetaCallSiteID].(string)
		return site, ""
	}
	return "", ""
}

// javaReturnChainMeta preserves the call site and intervening field path.
func javaReturnChainMeta(object *sitter.Node, src []byte, result *basetypes.ExtractionResult, ownerID string) map[string]any {
	site, path := javaReturnChainEvidence(object, src, result, ownerID)
	if site == "" || strings.Contains(path, "(") {
		return nil
	}
	return map[string]any{basetypes.MetaReceiverCallSite: site, basetypes.MetaReceiverFieldPath: path}
}

// javaFieldAccessStream adds nested selector nodes omitted by query match grouping.
func javaFieldAccessStream(root *sitter.Node, src []byte, accesses []javaDeferredFieldAccess) []javaDeferredFieldAccess {
	seen := make(map[uintptr]bool, len(accesses))
	for _, access := range accesses {
		if access.faNode != nil {
			seen[access.faNode.Id()] = true
		}
	}
	javasyntax.Walk(root, func(node *sitter.Node) bool {
		if node.Type() != "field_access" || seen[node.Id()] {
			return true
		}
		object, field := node.ChildByFieldName("object"), node.ChildByFieldName("field")
		if object == nil || field == nil {
			return true
		}
		seen[node.Id()] = true
		accesses = append(accesses, javaDeferredFieldAccess{receiver: object.Content(src), field: field.Content(src), line: int(node.StartPoint().Row) + 1, faNode: node})
		return true
	})
	return accesses
}

// buildJavaFieldIndex maps each declared receiver and field name to its node ID.
func (h *JavaHandler) buildJavaFieldIndex(result *basetypes.ExtractionResult) map[string]string {
	index := make(map[string]string)
	if result != nil && result.FileFactIndex != nil {
		for _, n := range javaIndexedFields(result) {
			if n == nil || n.Kind != basetypes.KindField {
				continue
			}
			receiver := nodeReceiverName(n)
			if receiver != "" && n.Name != "" {
				index[receiver+"::"+n.Name] = n.ID
			}
		}
		return index
	}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := n.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || n.Name == "" {
			continue
		}
		index[receiver+"::"+n.Name] = n.ID
	}
	return index
}

type javaFieldResolver struct {
	src         []byte
	em          *tsemitter.NodeEmitter
	fieldIndex  map[string]string
	fieldInfo   javaFieldInfoIndex
	methodOwner map[uintptr]string
	closureIDs  map[uintptr]string
}

// javaIndexedFields flattens the authoritative receiver index for field consumers.
func javaIndexedFields(result *basetypes.ExtractionResult) []*basetypes.Node {
	var fields []*basetypes.Node
	for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
		fields = append(fields, nodes...)
	}
	return fields
}

// newJavaFieldResolver indexes every AST callable, including same-line nested methods.
func (h *JavaHandler) newJavaFieldResolver(src []byte, em *tsemitter.NodeEmitter, closureIDs map[uintptr]string) *javaFieldResolver {
	r := &javaFieldResolver{src: src, em: em, fieldIndex: h.buildJavaFieldIndex(em.Result), fieldInfo: h.buildJavaFieldInfoIndex(em.Result), methodOwner: make(map[uintptr]string), closureIDs: closureIDs}
	r.methodOwner = javaMethodASTOwners(em.Root, em.Result)
	return r
}

// owner returns the nearest callable and whether the access belongs to a lambda.
func (r *javaFieldResolver) owner(access *sitter.Node) (string, bool) {
	for parent := access.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "lambda_expression" {
			return r.closureIDs[parent.Id()], true
		}
		if javasyntax.IsFunctionDeclaration(parent) {
			return r.methodOwner[parent.Id()], false
		}
	}
	return "", false
}

// methodID returns the nearest declaring method for parameters and this.
func (r *javaFieldResolver) methodID(access *sitter.Node) string {
	for parent := access.Parent(); parent != nil; parent = parent.Parent() {
		if javasyntax.IsFunctionDeclaration(parent) {
			return r.methodOwner[parent.Id()]
		}
	}
	return ""
}

// receiverType resolves every simple receiver through the shared lexical query.
func (r *javaFieldResolver) receiverType(access *sitter.Node, receiver, field string) string {
	result := r.em.Result
	baseType := func(base string) string {
		if base == "this" {
			return javaEnclosingReceiver(access, r.src)
		}
		typed, _ := javaLexicalReceiverType(result, access, base)
		return typed
	}
	object := access.ChildByFieldName("object")
	if object != nil && (object.Type() == "field_access" || object.Type() == "method_invocation") {
		return javaChainedReceiverType(object, r.src, r.fieldInfo, baseType)
	}
	if constructed := javasyntax.ConstructedReceiverType(object, r.src); constructed != "" {
		return constructed
	}
	if receiver == "this" {
		return baseType(receiver)
	}
	if typed, occupied := javaLexicalReceiverType(result, access, receiver); occupied {
		return typed
	}
	if r.fieldIndex[receiver+"::"+field] != "" {
		return receiver
	}
	return ""
}

// javaChainedReceiverType follows declared field types from a lexical receiver.
func javaChainedReceiverType(object *sitter.Node, src []byte, fields javaFieldInfoIndex, baseType func(string) string) string {
	if object == nil {
		return ""
	}
	switch object.Type() {
	case "identifier", "this":
		return baseType(object.Content(src))
	case "field_access":
		owner := javaChainedReceiverType(object.ChildByFieldName("object"), src, fields, baseType)
		name := object.ChildByFieldName("field")
		if owner == "" || name == nil {
			return ""
		}
		return javasyntax.NormalizeTypeName(fields[owner+"::"+name.Content(src)].fieldType)
	case "object_creation_expression":
		return javasyntax.ConstructedReceiverType(object, src)
	case "method_invocation":
		return javaLocalCallReturnType(object, src, fields, baseType)
	}
	return ""
}

// javaLocalCallReturnType accepts one exact method declaration on a proven receiver.
func javaLocalCallReturnType(call *sitter.Node, src []byte, fields javaFieldInfoIndex, baseType func(string) string) string {
	if call == nil || call.Type() != "method_invocation" {
		return ""
	}
	name := call.ChildByFieldName("name")
	args := call.ChildByFieldName("arguments")
	if name == nil || args == nil {
		return ""
	}
	class := javaCallReceiverClass(call, src, fields, baseType)
	if class == nil {
		return ""
	}
	body := class.ChildByFieldName("body")
	if body == nil {
		return ""
	}
	var matches []*sitter.Node
	for i := 0; i < int(body.NamedChildCount()); i++ {
		method := body.NamedChild(i)
		if method == nil || method.Type() != "method_declaration" {
			continue
		}
		methodName := method.ChildByFieldName("name")
		params := javasyntax.FormalParameters(method)
		if methodName == nil || params == nil || methodName.Content(src) != name.Content(src) || params.NamedChildCount() != args.NamedChildCount() {
			continue
		}
		matches = append(matches, method)
	}
	if len(matches) == 1 {
		return javasyntax.NormalizeTypeName(javasyntax.ReturnTypeRaw(matches[0], src))
	}
	var exact *sitter.Node
	for _, method := range matches {
		if !javaExactCallArguments(args, javasyntax.FormalParameters(method), src, baseType) {
			continue
		}
		if exact != nil {
			return ""
		}
		exact = method
	}
	if exact != nil {
		return javasyntax.NormalizeTypeName(javasyntax.ReturnTypeRaw(exact, src))
	}
	return ""
}

// javaExactCallArguments requires a known exact type at every argument position.
func javaExactCallArguments(args, params *sitter.Node, src []byte, baseType func(string) string) bool {
	if args == nil || params == nil || args.NamedChildCount() != params.NamedChildCount() {
		return false
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		argType := javasyntax.CanonicalTypeRef(javaExactArgumentType(args.NamedChild(i), src, baseType))
		paramType := javasyntax.CanonicalTypeRef(javasyntax.ParameterDeclaredType(params.NamedChild(i), src))
		if argType == "" || paramType == "" || argType != paramType {
			return false
		}
	}
	return true
}

// javaExactArgumentType returns only types determined directly by the expression.
func javaExactArgumentType(arg *sitter.Node, src []byte, baseType func(string) string) string {
	if arg == nil {
		return ""
	}
	switch arg.Type() {
	case "string_literal":
		return "java.lang.String"
	case "decimal_integer_literal":
		raw := arg.Content(src)
		if len(raw) > 0 && (raw[len(raw)-1] == 'L' || raw[len(raw)-1] == 'l') {
			return "long"
		}
		return "int"
	case "true", "false":
		return "boolean"
	case "object_creation_expression":
		return javasyntax.ConstructedReceiverType(arg, src)
	case "identifier":
		return baseType(arg.Content(src))
	case "parenthesized_expression":
		return javaExactArgumentType(arg.NamedChild(0), src, baseType)
	}
	return ""
}

// javaCallReceiverClass locates a unique local declaration for the callable receiver.
func javaCallReceiverClass(call *sitter.Node, src []byte, fields javaFieldInfoIndex, baseType func(string) string) *sitter.Node {
	object := call.ChildByFieldName("object")
	if object == nil || object.Content(src) == "this" {
		for class := call.Parent(); class != nil; class = class.Parent() {
			if class.Type() == "class_declaration" {
				return class
			}
		}
		return nil
	}
	typeName := javaChainedReceiverType(object, src, fields, baseType)
	if typeName == "" {
		return nil
	}
	root := call
	for root.Parent() != nil {
		root = root.Parent()
	}
	return javaUniqueRootClass(root, typeName, src)
}

// emit emits field facts only for the selected callable category.
func (r *javaFieldResolver) emit(accesses []javaDeferredFieldAccess, lambdasOnly bool) {
	for _, access := range accesses {
		if access.faNode == nil {
			continue
		}
		ownerID, inLambda := r.owner(access.faNode)
		if ownerID == "" || inLambda != lambdasOnly {
			continue
		}
		receiverType := r.receiverType(access.faNode, access.receiver, access.field)
		fieldID := r.fieldIndex[receiverType+"::"+access.field]
		if access.receiver == "this" {
			if directID, found := javaDirectClassFieldID(access.faNode, access.field, r.src, r.em.Result); found {
				fieldID = directID
			} else if inheritedID, found := javaInheritedClassFieldID(access.faNode, access.field, r.src, r.em.Result); found {
				fieldID = inheritedID
			}
		}
		if receiverType != "" && fieldID == "" && access.receiver == "this" {
			if parent := javaEnclosingSuperclass(access.faNode, r.src); parent != "" {
				r.emitUnresolvedInheritedField(access, ownerID, receiverType, parent)
			}
		}
		if receiverType == "" || fieldID == "" {
			r.emitReturnChainField(access, ownerID)
			continue
		}
		to := basetypes.ToNode{ID: fieldID, IsResolved: true}
		meta := map[string]any{basetypes.MetaReceiverType: receiverType}
		if access.isRead() {
			r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeReads, SourceNode: access.faNode, Meta: meta}))
		}
		if access.isWrite() {
			r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeWrites, SourceNode: access.faNode, Meta: meta}))
		}
	}
}

// emitReturnChainField preserves unresolved field accesses with independent call-return evidence.
func (r *javaFieldResolver) emitReturnChainField(access javaDeferredFieldAccess, ownerID string) {
	object := access.faNode.ChildByFieldName("object")
	if object == nil {
		return
	}
	meta := javaReturnChainMeta(object, r.src, r.em.Result, ownerID)
	if meta == nil {
		return
	}
	to := basetypes.ToNode{NodeKind: basetypes.KindField, Name: access.field, Language: basetypes.LanguageJava, IsResolved: false}
	if access.isRead() {
		r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeReads, SourceNode: access.faNode, Meta: meta, Classification: basetypes.UnresolvedTargetClassification(), Origin: basetypes.OriginASTInferred}))
	}
	if access.isWrite() {
		r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeWrites, SourceNode: access.faNode, Meta: meta, Classification: basetypes.UnresolvedTargetClassification(), Origin: basetypes.OriginASTInferred}))
	}
}

// emitUnresolvedInheritedField keeps a cross-file field access available for exact graph resolution.
func (r *javaFieldResolver) emitUnresolvedInheritedField(access javaDeferredFieldAccess, ownerID, receiverType, parent string) {
	to := basetypes.ToNode{NodeKind: basetypes.KindField, Name: access.field, Language: basetypes.LanguageJava, IsResolved: false}
	meta := map[string]any{basetypes.MetaReceiverType: receiverType, basetypes.MetaScopeParent: parent}
	if access.isRead() {
		r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeReads, SourceNode: access.faNode, Meta: meta, Classification: basetypes.UnresolvedTargetClassification(), Origin: basetypes.OriginASTInferred}))
	}
	if access.isWrite() {
		r.em.Result.AddEdge(r.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: to, Kind: basetypes.EdgeWrites, SourceNode: access.faNode, Meta: meta, Classification: basetypes.UnresolvedTargetClassification(), Origin: basetypes.OriginASTInferred}))
	}
}
