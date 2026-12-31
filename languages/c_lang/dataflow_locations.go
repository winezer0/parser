package c_lang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	cLocationIdentifier  = "identifier"
	cLocationFunction    = "function_definition"
	cLocationIf          = "if_statement"
	cLocationFor         = "for_statement"
	cLocationWhile       = "while_statement"
	cLocationDo          = "do_statement"
	cLocationSwitch      = "switch_statement"
	cLocationArray       = "array_declarator"
	cLocationPointer     = "pointer_declarator"
	cLocationInitializer = "initializer_list"
	cLocationDesignated  = "initializer_pair"
)

// locationValues retains one bounded location state per C callable and flow stage.
func (w *cFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// memberLocation binds actual field accesses using the authoritative C declaration context.
func (w *cFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil || (node.Type() != operationSyntaxFieldExpression && node.Type() != operationSyntaxSubscriptExpression) {
		return tsemitter.LocationAccess{}, false
	}
	receiver := node.ChildByFieldName(sourceAccessArgument)
	object := w.locationObject(receiver)
	if object == "" {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID}
	if node.Type() == operationSyntaxSubscriptExpression {
		location.Key = cLocationIndex(node.ChildByFieldName(sourceAccessIndex), w.src)
	} else {
		field := node.ChildByFieldName(sourceAccessField)
		if field == nil {
			return tsemitter.LocationAccess{}, false
		}
		location.Field = field.Content(w.src)
	}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: cConditionalLocation(node)}, true
}

// locationObject follows the actual lexical declaration and explicit pointer assignment.
func (w *cFlowWalker) locationObject(receiver *sitter.Node) string {
	if receiver != nil && receiver.Type() == sourceAccessPointerExpression {
		return w.locationObject(receiver.ChildByFieldName(sourceAccessArgument))
	}
	if receiver == nil || receiver.Type() != cLocationIdentifier {
		return ""
	}
	binding := w.tenv.resolve(w.ownerID, receiver.Content(w.src), receiver)
	if binding == nil {
		return ""
	}
	ids := w.scope.bindings[binding.key]
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// cLocationIndex respects native integer prefixes and leaves unsupported suffixes unknown.
func cLocationIndex(node *sitter.Node, source []byte) basetypes.ValueKey {
	if node == nil || node.Type() != sourceAccessNumberLiteral {
		return basetypes.ValueKey{}
	}
	return valueflow.IntegerIndex(node.Content(source), 0)
}

// bindLocationObject preserves pointer aliases and snapshots value-object assignments.
func (w *cFlowWalker) bindLocationObject(target string, declarator, expression *sitter.Node) {
	source := w.locationObject(expression)
	isArray := sitter.ContainsNamedType(declarator, cLocationArray)
	if !isArray && sitter.ContainsNamedType(declarator, cLocationPointer) {
		w.locationValues().BindConditionalObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: cConditionalLocation(expression)})
		return
	}
	w.locationValues().BindCopyObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: cConditionalLocation(expression)})
	if isArray && expression.Type() == cLocationInitializer {
		w.initializeArrayLocations(target, expression)
	}
}

// initializeArrayLocations emits each positional initializer at its actual element expression.
func (w *cFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	unknown := false
	for i := 0; i < int(expression.NamedChildCount()); i++ {
		entry := expression.NamedChild(i)
		key := valueflow.DecimalIndex(strconv.Itoa(i))
		if entry.Type() == cLocationDesignated {
			unknown = true
		}
		if unknown {
			key = basetypes.ValueKey{}
		}
		access := tsemitter.LocationAccess{Node: entry, OwnerID: w.ownerID, Conditional: cConditionalLocation(expression),
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID, Key: key}}
		w.writeLocationValue(access, entry)
	}
}

// writeLocationValue records actual call returns rather than collapsing calls into declarations.
func (w *cFlowWalker) writeLocationValue(access tsemitter.LocationAccess, expression *sitter.Node) {
	if expression.Type() == operationSyntaxCallExpression {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.recordCCallResult(expression, target, cPosition(expression).Line)
		return
	}
	w.locationValues().Write(access, w.exprSources(expression), access.Conditional)
}

// cConditionalLocation keeps control-dependent writes weak during query-driven traversal.
func cConditionalLocation(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case cLocationFunction:
			return false
		case cLocationIf, cLocationFor, cLocationWhile, cLocationDo, cLocationSwitch:
			return true
		}
	}
	return false
}
