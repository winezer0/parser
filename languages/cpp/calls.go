package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppMethodInfo is method index info
type cppMethodInfo struct {
	id         string
	returnType string
	arity      int
	signature  string
}

// cppMethodIndex is the method index: receiverType::methodName -> []cppMethodInfo receiverType::methodName  []cppMethodInfo
type cppMethodIndex map[string][]cppMethodInfo

// cppDeferredCall is a deferred call
type cppDeferredCall struct {
	name        string
	receiver    string
	packagePath string
	moduleClass basetypes.ModuleClass
	line        int
	isMember    bool
	isNew       bool
	node        *sitter.Node
	argCount    *basetypes.ArityRange
}

// emitCppDeferredCalls emits deferred call edges
func (h *CppHandler) emitCppDeferredCalls(em *tsemitter.NodeEmitter, src []byte, calls []cppDeferredCall, funcRanges *funcRange, declarations *cppDeclarationContext) {
	result := em.Result
	root := em.Root
	if root == nil || len(calls) == 0 {
		return
	}
	if funcRanges == nil {
		funcRanges = buildFuncRanges(result)
	}
	if len(funcRanges.Ranges()) == 0 {
		return
	}
	methodIndex := h.buildCppMethodIndex(result)
	owners := buildCppFunctionBodies(root, em.Result)
	for _, call := range calls {
		callerID := cppFactOwnerIDAt(call.node, owners, result)
		if callerID == "" {
			continue
		}
		lexicalMeta, lexicalReceiver := declarations.callEvidence(call)
		lexicalMeta = returns.MergeReturnUsageMeta(lexicalMeta, call.node, src, returns.ExplicitReturnUsageSpec)
		if target := declarations.selectedCallable(call); target.ID != "" {
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, ArgCount: call.argCount, Meta: lexicalMeta}))
			continue
		}
		if lexicalMeta[basetypes.MetaLexicalState] == basetypes.LexicalAbsent && emitCppDynamicCall(em, call, callerID, src, lexicalMeta) {
			continue
		}
		if call.isNew {
			h.emitCppNewCallEdge(em, call, callerID, declarations)
			continue
		}
		receiverType := lexicalReceiver
		if receiverType != "" {
			if method := findCppMethodInfo(methodIndex, receiverType, call.name, cppCallArity(call.node)); method.id != "" {
				toNode := basetypes.ToNode{ID: method.id, IsResolved: true, ArgCount: call.argCount}
				meta := lexicalMeta
				basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceTyped)
				edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
				result.AddEdge(edge)
				continue
			}
		}
		var target basetypes.ToNode
		selected := declarations.lookup(call.node, call.name, "")
		if !call.isMember && selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
			target = basetypes.ToNode{NodeKind: basetypes.KindType, Name: call.name, TypeName: selected.Binding.TypeName, Language: basetypes.LanguageCpp}
		} else if call.isMember && lexicalMeta[basetypes.MetaLookupQualifiedName] == nil {
			target = basetypes.ToNode{Name: call.name, TypeName: "*", Method: call.name, Language: basetypes.LanguageCpp, NodeKind: basetypes.KindMethod, IsResolved: false}
		} else {
			target = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: call.name, Language: basetypes.LanguageCpp, PkgName: call.packagePath, IsResolved: false}
		}
		meta := lexicalMeta
		if receiverType != "" {
			basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceTyped)
		}
		classification := basetypes.TargetClassification{}
		origin := ""
		if call.moduleClass != basetypes.ModuleUnknown {
			classification = basetypes.ImportTargetClassification(call.moduleClass)
			origin = basetypes.OriginASTInferred
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, ArgCount: call.argCount, Meta: meta, Classification: classification, Origin: origin})
		result.AddEdge(edge)
	}
}

// emitCppNewCallEdge emits new expression call edge  new
func (h *CppHandler) emitCppNewCallEdge(em *tsemitter.NodeEmitter, call cppDeferredCall, callerID string, declarations *cppDeclarationContext) {
	result := em.Result
	meta, receiverType := declarations.callEvidence(call)
	target := basetypes.ToNode{NodeKind: basetypes.KindType, Name: call.name, TypeName: receiverType}
	if receiverType != "" {
		basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceExplicit)
		selected := declarations.lookup(call.node.ChildByFieldName("type"), call.name, basetypes.LexicalNamespaceType)
		if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
			at := selected.Binding.Declaration
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindType && node.Name == call.name && node.QualName == receiverType &&
					node.StartLine == at.Line && node.StartCol == at.Column && node.Meta[basetypes.MetaTypeAlias] != true {
					target = node.IdentityTarget()
					break
				}
			}
		}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, ArgCount: call.argCount, Meta: meta})
	result.AddEdge(edge)
}

// buildCppMethodIndex builds the method index
func (h *CppHandler) buildCppMethodIndex(result *basetypes.ExtractionResult) cppMethodIndex {
	index := make(cppMethodIndex)
	nodes := result.Nodes
	if result != nil && result.FileFactIndex != nil {
		nodes = result.FileFactIndex.Functions()
	}
	for _, node := range nodes {
		if node == nil || node.Kind != basetypes.KindMethod {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" {
			continue
		}
		returnType, _ := node.Meta[basetypes.MetaReturnType].(string)
		params, _ := node.Meta[basetypes.MetaParams].([]string)
		signature, _ := node.Meta[basetypes.MetaSignature].(string)
		info := cppMethodInfo{
			id:         node.ID,
			returnType: cppNormalizeTypeName(returnType),
			arity:      len(params),
			signature:  signature,
		}
		for _, key := range cppMethodIndexKeys(node.PkgName, receiver, node.Name) {
			index[key] = append(index[key], info)
		}
	}
	return index
}

// cppMethodIndexKeys returns unqualified and namespace-qualified method lookup keys.
func cppMethodIndexKeys(pkgName, receiver, methodName string) []string {
	key := receiver + "::" + methodName
	keys := []string{key}
	if pkgName == "" || strings.Contains(receiver, "::") {
		return keys
	}
	qualified := pkgName + "::" + key
	if qualified != key {
		keys = append(keys, qualified)
	}
	return keys
}

// findCppMethodInfo finds matching method info (prefer by argument count)
func findCppMethodInfo(index cppMethodIndex, receiverType, methodName string, arity int) cppMethodInfo {
	candidates := index[receiverType+"::"+methodName]
	if arity >= 0 {
		var matching cppMethodInfo
		for _, candidate := range candidates {
			if candidate.arity == arity {
				if matching.id != "" && (matching.signature == "" || matching.signature != candidate.signature) {
					return cppMethodInfo{}
				}
				if matching.id == "" {
					matching = candidate
				}
			}
		}
		return matching
	}
	if len(candidates) > 0 {
		matching := candidates[0]
		for _, candidate := range candidates[1:] {
			if matching.signature == "" || matching.signature != candidate.signature {
				return cppMethodInfo{}
			}
		}
		return matching
	}
	return cppMethodInfo{}
}

// cppNewArgCount gets the argument count of a new expression  new
func cppNewArgCount(node *sitter.Node) *basetypes.ArityRange {
	if node == nil || node.Type() != "new_expression" {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "argument_list" {
			count := 0
			for j := 0; j < int(child.NamedChildCount()); j++ {
				if child.NamedChild(j) != nil {
					count++
				}
			}
			return basetypes.ArityPtr(basetypes.ExactArity(count))
		}
	}
	return nil
}

// cppCallArity gets the argument count in a call expression (excluding receiver)  receiver
func cppCallArity(node *sitter.Node) int {
	if node == nil || node.Type() != "call_expression" {
		return -1
	}
	args := cppArgumentList(node)
	if args == nil {
		return 0
	}
	count := arity.CountArguments(args)
	if count == nil || count.Max == nil || *count.Max != count.Min {
		return -1
	}
	return count.Min
}

func cppArgumentList(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	return node.ChildByFieldName("arguments")
}

// cppCallName gets the function/method name from a call expression /
func cppCallName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	function := node.ChildByFieldName("function")
	if function == nil {
		return ""
	}
	switch function.Type() {
	case "identifier":
		return strings.TrimSpace(function.Content(src))
	case "template_function":
		if name := function.ChildByFieldName("name"); name != nil {
			return strings.TrimSpace(name.Content(src))
		}
	case "field_expression":
		if field := function.ChildByFieldName("field"); field != nil {
			return strings.TrimSpace(field.Content(src))
		}
	case "qualified_identifier":
		return cppQualifiedCallName(function, src)
	}
	if function.Type() == "call_expression" {
		return ""
	}
	if base := cppLexicalBase(function); base != nil {
		return base.Content(src)
	}
	return ""
}

// uniqueCppCalls retains one syntax occurrence when specialized query patterns overlap.
func uniqueCppCalls(calls []cppDeferredCall) []cppDeferredCall {
	seen := make(map[uint32]bool)
	result := make([]cppDeferredCall, 0, len(calls))
	for _, call := range calls {
		if call.node == nil || call.name == "" || seen[call.node.StartByte()] {
			continue
		}
		seen[call.node.StartByte()] = true
		result = append(result, call)
	}
	return result
}

// cppCallReceiverText gets the receiver text from a call expression
func cppCallReceiverText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	function := node.ChildByFieldName("function")
	if function == nil {
		return ""
	}
	switch function.Type() {
	case "field_expression":
		if recv := cppFieldExpressionReceiverNode(function); recv != nil {
			return strings.TrimSpace(recv.Content(src))
		}
	case "qualified_identifier":
		return cppQualifiedIdentifierScope(function, src)
	}
	return ""
}

// cppIsMemberCallNode checks if the node is a member call
func cppIsMemberCallNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	function := node.ChildByFieldName("function")
	if function == nil {
		return false
	}
	return function.Type() == "field_expression" || function.Type() == "qualified_identifier"
}

// cppFieldExpressionReceiverNode gets the receiver node of a field_expression  field_expression
func cppFieldExpressionReceiverNode(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "field_expression" {
		return nil
	}
	return node.ChildByFieldName("argument")
}

// cppMemberCallReceiverText gets the receiver text of a member call
func cppMemberCallReceiverText(callNode *sitter.Node, src []byte) string {
	if callNode == nil {
		return ""
	}
	function := callNode.ChildByFieldName("function")
	if function == nil || function.Type() != "field_expression" {
		return ""
	}
	if recv := cppFieldExpressionReceiverNode(function); recv != nil {
		return strings.TrimSpace(recv.Content(src))
	}
	return ""
}

// cppQualifiedCallReceiverText gets the receiver text of a qualified call
func cppQualifiedCallReceiverText(callNode *sitter.Node, src []byte) string {
	if callNode == nil {
		return ""
	}
	function := callNode.ChildByFieldName("function")
	if function == nil || function.Type() != "qualified_identifier" {
		return ""
	}
	return cppQualifiedIdentifierScope(function, src)
}

// cppQualifiedIdentifierScope gets the scope of a qualified identifier
func cppQualifiedIdentifierScope(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	parts := []string{}
	for current := node; current != nil && current.Type() == "qualified_identifier"; current = current.ChildByFieldName("name") {
		if scope := current.ChildByFieldName("scope"); scope != nil {
			parts = append(parts, strings.TrimSpace(scope.Content(src)))
		}
	}
	return strings.Join(parts, "::")
}

// cppQualifiedCallName returns the terminal callable name without discarding its separate scope.
func cppQualifiedCallName(node *sitter.Node, src []byte) string {
	for node != nil && node.Type() == "qualified_identifier" {
		node = node.ChildByFieldName("name")
	}
	if node == nil {
		return ""
	}
	return strings.TrimSpace(node.Content(src))
}
