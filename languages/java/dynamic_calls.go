package java

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	javaReflectionInvokeName         = "invoke"
	javaReflectionLookupName         = "getMethod"
	javaReflectionDeclaredLookupName = "getDeclaredMethod"
)

// javaReflectionLookup admits only the actual lookup receiver of the invocation.
func javaReflectionLookup(call *sitter.Node, src []byte) *sitter.Node {
	if call == nil {
		return nil
	}
	lookup := call.ChildByFieldName(sourceAccessObject)
	if lookup == nil || lookup.Type() != operationSyntaxMethodInvocation {
		return nil
	}
	name := lookup.ChildByFieldName(operationNameField)
	if name == nil || (name.Content(src) != javaReflectionLookupName && name.Content(src) != javaReflectionDeclaredLookupName) {
		return nil
	}
	return lookup
}

// javaSourceReflectionLookup supplies typed lookup evidence to the shared priority policy.
func (h *JavaHandler) javaSourceReflectionLookup(call javaDeferredCall, context javaCallReceiverContext, file string) bool {
	lookup := javaReflectionLookup(call.callNode, context.src)
	if lookup == nil {
		return false
	}
	receiver := lookup.ChildByFieldName(sourceAccessObject)
	if receiver == nil {
		return false
	}
	typeName, evidence := h.resolveJavaCallReceiverType(receiver.Content(context.src), lookup, context)
	return dynamicdispatch.PreferSourceCall(context.result, dynamicdispatch.SourceCallEvidence{
		SourceFile: file, ReceiverType: typeName, ReceiverEvidence: evidence,
		Method: lookup.ChildByFieldName(operationNameField).Content(context.src),
	})
}

func (h *JavaHandler) emitJavaReflectionTypeLookup(c javaDeferredCall, callerID string, src []byte, em *tsemitter.NodeEmitter, receiverCtx javaCallReceiverContext) bool {
	if c.callNode == nil || !c.isSelector || c.name != "forName" || (c.receiver != "Class" && c.receiver != "java.lang.Class") {
		return false
	}
	if c.receiver == "Class" {
		recvType, evidence := h.resolveJavaCallReceiverType(c.receiver, c.callNode, receiverCtx)
		if evidence == basetypes.ReceiverEvidenceTyped && recvType != "Class" {
			return false
		}
		if javaReflectionClassShadowed(em.Result) {
			return false
		}
	}
	expression := c.callNode.Content(src)
	key, keyKind, ok := javaReflectionLookupKey(expression)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType, Name: key, Language: basetypes.LanguageJava,
		IsResolved: false, ArgCount: c.argCount,
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismTypeLookup, Expression: expression,
		Key: key, KeyKind: keyKind, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	})
	em.Result.AddEdge(edge)
	return true
}

// javaReflectionClassShadowed reports whether a file defines another Class symbol.
func javaReflectionClassShadowed(result *basetypes.ExtractionResult) bool {
	if result == nil {
		return false
	}
	for _, binding := range result.ImportBindingFacts {
		if binding.LocalName == "Class" && binding.ImportPath != "java/lang/Class" {
			return true
		}
	}
	for _, node := range result.Nodes {
		if node != nil && node.Name == "Class" && (node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface) {
			return true
		}
	}
	return false
}

// emitJavaReflectionCall emits getMethod(...).invoke(...) as one dynamic fact.
func (h *JavaHandler) emitJavaReflectionCall(c javaDeferredCall, callerID string, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.callNode == nil || !c.isSelector || c.name != javaReflectionInvokeName {
		return false
	}
	lookup := javaReflectionLookup(c.callNode, src)
	if lookup == nil {
		return false
	}
	expression := c.callNode.Content(src)
	arguments := lookup.ChildByFieldName(operationArgumentsField)
	if arguments == nil {
		return false
	}
	key, keyKind, ok := javaReflectionKey(lookup.ChildByFieldName(operationNameField).Content(src) + arguments.Content(src))
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: key, Method: key, Language: basetypes.LanguageJava, IsResolved: false, ArgCount: c.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismReflection, Expression: expression,
		Key: key, KeyKind: keyKind, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	})
	em.Result.AddEdge(edge)
	return true
}

func javaReflectionLookupKey(expression string) (string, basetypes.DynamicKeyKind, bool) {
	marker := "forName("
	start := strings.Index(expression, marker)
	if start < 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	value := javaReflectionFirstArgument(expression[start+len(marker):])
	if isJavaIdentifier(value) {
		return value, basetypes.DynamicKeyConstant, true
	}
	if len(value) < 2 || value[0] != '"' {
		return "", basetypes.DynamicKeyUnknown, false
	}
	key, err := strconv.Unquote(value)
	return key, basetypes.DynamicKeyLiteral, err == nil && key != ""
}

func javaReflectionKey(expression string) (string, basetypes.DynamicKeyKind, bool) {
	for _, marker := range []string{"getMethod(", "getDeclaredMethod("} {
		start := strings.Index(expression, marker)
		if start < 0 {
			continue
		}
		value := strings.TrimSpace(expression[start+len(marker):])
		firstArg := javaReflectionFirstArgument(value)
		if isJavaIdentifier(firstArg) {
			return firstArg, basetypes.DynamicKeyConstant, true
		}
		if len(firstArg) < 2 || firstArg[0] != '"' {
			continue
		}
		key, err := strconv.Unquote(firstArg)
		if err == nil && key != "" {
			return key, basetypes.DynamicKeyLiteral, true
		}
	}
	return "", basetypes.DynamicKeyUnknown, false
}

func javaReflectionFirstArgument(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if value[0] == '"' {
		for i := 1; i < len(value); i++ {
			if value[i] != '"' || value[i-1] == '\\' {
				continue
			}
			return value[:i+1]
		}
		return ""
	}
	if end := strings.IndexAny(value, ",)"); end >= 0 {
		return strings.TrimSpace(value[:end])
	}
	return value
}

func isJavaIdentifier(value string) bool {
	if value == "" || (value[0] < 'A' || value[0] > 'Z') && (value[0] < 'a' || value[0] > 'z') && value[0] != '_' {
		return false
	}
	for i := 1; i < len(value); i++ {
		ch := value[i]
		if (ch < 'A' || ch > 'Z') && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') && ch != '_' {
			return false
		}
	}
	return true
}
