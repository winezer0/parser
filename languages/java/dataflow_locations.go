package java

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	javaLocationIf               = "if_statement"
	javaLocationFor              = "for_statement"
	javaLocationEnhancedFor      = "enhanced_for_statement"
	javaLocationWhile            = "while_statement"
	javaLocationDo               = "do_statement"
	javaLocationSwitch           = "switch_expression"
	javaLocationTry              = "try_statement"
	javaLocationArrayInitializer = "array_initializer"
	javaLocationArrayCreation    = "array_creation_expression"
)

// javaConditionalLocation identifies control regions whose writes require weak updates.
func javaConditionalLocation(node *sitter.Node) bool {
	switch node.Type() {
	case javaLocationIf, javaLocationFor, javaLocationEnhancedFor, javaLocationWhile, javaLocationDo, javaLocationSwitch, javaLocationTry:
		return true
	}
	return false
}

// locationValues reuses the common value emitter and bounded location state.
func (w *javaFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// locationObject resolves the current reference version independently of scalar sources.
func (w *javaFlowWalker) locationObject(node *sitter.Node) string {
	for node != nil && node.Type() == operationSyntaxParenthesizedValue {
		node = node.NamedChild(0)
	}
	if node != nil && node.Type() == operationSyntaxMethodInvocation && w.mode == javaFlowFull {
		return w.javaCallResultObject(node, "")
	}
	if node == nil || node.Type() != sourceAccessIdentifier {
		return ""
	}
	selected := javaLexicalLookup(w.em.Result, node, node.Content(w.src), basetypes.LexicalNamespaceValue)
	if !basetypes.HasLexicalStorageBinding(selected) {
		return ""
	}
	binding := javaSelectedBinding(w.em, node, selected.Binding)
	if current := w.scope.bindings[selected.Binding.Name]; len(current) == 1 {
		kind := w.em.Result.EndpointIdentity(current[0]).NodeKind
		if kind == basetypes.KindLocal || kind == basetypes.KindParam {
			binding.id = current[0]
		}
	}
	kind := w.em.Result.EndpointIdentity(binding.id).NodeKind
	if kind != basetypes.KindLocal && kind != basetypes.KindParam {
		return ""
	}
	return w.locationValues().ObjectID(binding.id)
}

// javaUncertainStorageArgument retains an occupied reference when only its runtime value is unknown.
func (w *javaFlowWalker) javaUncertainStorageArgument(node *sitter.Node) string {
	if node == nil || node.Type() != sourceAccessIdentifier {
		return ""
	}
	lookup := javaLexicalLookup(w.em.Result, node, node.Content(w.src), basetypes.LexicalNamespaceValue)
	if lookup.State != basetypes.LexicalUnknown || !basetypes.HasLexicalStorageBinding(lookup) {
		return ""
	}
	return javaSelectedBinding(w.em, node, lookup.Binding).id
}

// memberLocation binds actual field and array operations to lexical object references.
func (w *javaFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{OwnerID: w.ownerID}
	switch node.Type() {
	case operationSyntaxFieldAccess:
		location.ObjectID = w.locationObject(node.ChildByFieldName(sourceAccessObject))
		if field := node.ChildByFieldName(sourceAccessField); field != nil {
			location.Field = field.Content(w.src)
		}
	case operationSyntaxArrayAccess:
		location.ObjectID = w.locationObject(node.ChildByFieldName(sourceAccessArray))
		location.Key = w.arrayLocationKey(node.ChildByFieldName(sourceAccessIndex))
	default:
		return tsemitter.LocationAccess{}, false
	}
	if location.ObjectID == "" {
		return tsemitter.LocationAccess{}, false
	}
	if w.em.Result.EndpointIdentity(location.ObjectID).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0}, true
}

// arrayLocationKey records exact decimal indexes and preserves uncertainty for other expressions.
func (w *javaFlowWalker) arrayLocationKey(node *sitter.Node) basetypes.ValueKey {
	if node == nil || node.Type() != sourceAccessDecimalIntegerLiteral {
		return basetypes.ValueKey{}
	}
	return valueflow.DecimalIndex(strings.ReplaceAll(node.Content(w.src), "_", ""))
}

// initializeArrayLocations records each explicit array element at its allocation and index.
func (w *javaFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	if expression == nil {
		return
	}
	if expression.Type() == javaLocationArrayCreation {
		w.javaRecordArrayObject(target)
		expression = expression.ChildByFieldName(operationValueField)
	}
	if expression == nil || expression.Type() != javaLocationArrayInitializer {
		return
	}
	w.javaRecordArrayObject(target)
	for index := 0; index < int(expression.NamedChildCount()); index++ {
		value := expression.NamedChild(index)
		access := tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID,
				Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.Itoa(index)}}}
		w.writeLocationValue(access, value)
	}
}

// writeLocationValue binds native call results without using the callable as its returned value.
func (w *javaFlowWalker) writeLocationValue(access tsemitter.LocationAccess, value *sitter.Node) {
	object := w.locationObject(value)
	if value != nil && value.Type() == operationSyntaxMethodInvocation {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.bindJavaReference(target, "", value)
		w.recordJavaCallResult(value, target, basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row))
		w.locationValues().BindLocationReference(access, object)
		return
	}
	w.locationValues().Write(access, w.javaExprSources(value), access.Conditional)
	w.locationValues().BindLocationReference(access, object)
}
