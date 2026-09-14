package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppMethodInfo is method index info
type cppMethodInfo struct {
	id         string
	returnType string
	arity      int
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
func (h *CppHandler) emitCppDeferredCalls(em *tsemitter.NodeEmitter, src []byte, calls []cppDeferredCall, nsMap cppNamespaceMap, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv) {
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
	if localTypeEnvs == nil {
		localTypeEnvs = buildCppLocalTypeEnvs(root, src, funcRanges)
	}
	typeIndex := h.buildCppTypeIndex(result, nsMap)
	methodIndex := h.buildCppMethodIndex(result)
	for _, call := range calls {
		callerID := findEnclosingFunc(funcRanges, call.line)
		if callerID == "" {
			continue
		}
		if emitCppDynamicCall(em, call, callerID, src) {
			continue
		}
		if call.isNew {
			h.emitCppNewCallEdge(em, call, callerID, typeIndex)
			continue
		}
		receiverType := resolveCppCallReceiverType(call, callerID, src, localTypeEnvs, typeIndex, methodIndex)
		if receiverType != "" {
			if method := findCppMethodInfo(methodIndex, receiverType, call.name, cppCallArity(call.node)); method.id != "" {
				toNode := basetypes.ToNode{ID: method.id, IsResolved: true, ArgCount: call.argCount}
				meta := map[string]any{}
				basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceTyped)
				edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
				result.AddEdge(edge)
				continue
			}
		}
		var target basetypes.ToNode
		if call.isMember {
			target = basetypes.ToNode{TypeName: "*", Method: call.name, Language: basetypes.LanguageCpp, NodeKind: basetypes.KindMethod, IsResolved: false}
		} else {
			target = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: call.name, Language: basetypes.LanguageCpp, PkgName: call.packagePath, IsResolved: false}
		}
		meta := map[string]any(nil)
		if receiverType != "" {
			meta = map[string]any{}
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
func (h *CppHandler) emitCppNewCallEdge(em *tsemitter.NodeEmitter, call cppDeferredCall, callerID string, typeIndex map[string]bool) {
	result := em.Result
	var target basetypes.ToNode
	if typeIndex[call.name] {
		target = basetypes.ToNode{NodeKind: basetypes.KindType, Name: call.name, TypeName: call.name, IsResolved: false}
	} else {
		target = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: call.name, IsResolved: false}
	}
	receiverType := cppNormalizeTypeName(call.name)
	meta := map[string]any(nil)
	if typeIndex[receiverType] {
		meta = map[string]any{}
		basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceExplicit)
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
		key := receiver + "::" + node.Name
		index[key] = append(index[key], cppMethodInfo{
			id:         node.ID,
			returnType: cppNormalizeTypeName(returnType),
			arity:      len(params),
		})
	}
	return index
}

// findCppMethodInfo finds matching method info (prefer by argument count)
func findCppMethodInfo(index cppMethodIndex, receiverType, methodName string, arity int) cppMethodInfo {
	candidates := index[receiverType+"::"+methodName]
	if len(candidates) == 0 {
		return cppMethodInfo{}
	}
	if arity >= 0 {
		for _, candidate := range candidates {
			if candidate.arity == arity {
				return candidate
			}
		}
	}
	return candidates[0]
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
	if args := node.ChildByFieldName("arguments"); args != nil {
		return args
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "argument_list" {
			return child
		}
	}
	return nil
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
	case "field_expression":
		if field := function.ChildByFieldName("field"); field != nil {
			return strings.TrimSpace(field.Content(src))
		}
	case "qualified_identifier":
		if name := function.ChildByFieldName("name"); name != nil {
			return strings.TrimSpace(name.Content(src))
		}
	}
	return ""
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
	if argument := node.ChildByFieldName("argument"); argument != nil {
		return argument
	}
	if object := node.ChildByFieldName("object"); object != nil {
		return object
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil || child.Type() == "field_identifier" {
			continue
		}
		return child
	}
	return nil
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
	if scope := node.ChildByFieldName("scope"); scope != nil {
		return strings.TrimSpace(scope.Content(src))
	}
	text := strings.TrimSpace(node.Content(src))
	name := node.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	suffix := "::" + strings.TrimSpace(name.Content(src))
	if strings.HasSuffix(text, suffix) {
		return strings.TrimSpace(strings.TrimSuffix(text, suffix))
	}
	return ""
}
