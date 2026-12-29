package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// bindJavaReference distinguishes reference assignments from opaque call-result allocations.
func (w *javaFlowWalker) bindJavaReference(target, targetType string, expression *sitter.Node) {
	value := expression
	for value != nil && value.Type() == operationSyntaxParenthesizedValue {
		value = value.NamedChild(0)
	}
	object := ""
	if value != nil && value.Type() == operationSyntaxMethodInvocation && w.mode == javaFlowFull {
		object = w.javaCallResultObject(value, targetType)
	} else {
		object = w.locationObject(value)
	}
	w.locationValues().BindConditionalObject(target, object, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
}

// javaCallResultObject retains a possible receiver alias for a compatible opaque reference result.
// Different declared types do not establish alias identity; their ordinary opaque value flow remains.
func (w *javaFlowWalker) javaCallResultObject(call *sitter.Node, targetType string) string {
	if object := w.resultObjects[call.Id()]; object != "" {
		return object
	}
	if w.resultObjects == nil {
		w.resultObjects = make(map[uintptr]string)
	}
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	target := w.javaEnsureLocalNode(javaCallResultLocalName, line, column, targetType)
	receiver := call.ChildByFieldName(sourceAccessObject)
	source := w.locationObject(receiver)
	if targetType != "" && javaExactArgumentType(receiver, w.src, func(name string) string { return w.scope.types[name] }) != targetType {
		source = ""
	}
	access := tsemitter.LocationAccess{Node: call, Conditional: w.controlDepth > 0}
	w.locationValues().BindPossibleObject(target, source, w.ownerID, access)
	object := w.locationValues().ObjectID(target)
	w.resultObjects[call.Id()] = object
	return object
}
