package csharp

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	csLocationInvocation       = "invocation_expression"
	csLocationMethod           = "method_declaration"
	csLocationLambda           = "lambda_expression"
	csLocationAnonymous        = "anonymous_method_expression"
	csLocationIf               = "if_statement"
	csLocationFor              = "for_statement"
	csLocationForeach          = "foreach_statement"
	csLocationWhile            = "while_statement"
	csLocationDo               = "do_statement"
	csLocationSwitch           = "switch_statement"
	csLocationTry              = "try_statement"
	csLocationArrayCreation    = "array_creation_expression"
	csLocationImplicitArray    = "implicit_array_creation_expression"
	csLocationArrayInitializer = "initializer_expression"
)

// locationValues shares bounded location updates without replacing C# lexical lookup.
func (w *csFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// locationObject resolves exactly one lexical receiver and its current reference binding.
func (w *csFlowWalker) locationObject(node *sitter.Node) string {
	if node == nil || node.Type() != sourceAccessIdentifier {
		return ""
	}
	if context, production := w.lexicalContext(); production {
		lookup := context.lookup(node, node.Content(w.src), "")
		if !basetypes.HasLexicalStorageBinding(lookup) {
			return ""
		}
		key := w.flowBindingKey(node, node.Content(w.src), true)
		if bindings := w.scope.bindings[key]; len(bindings) == 1 {
			return w.locationValues().ObjectID(bindings[0])
		}
		if declaration := context.bindingGraphNode(lookup.Binding); declaration != nil {
			return w.locationValues().ObjectID(declaration.ID)
		}
		return ""
	}
	ids := w.selectedFlowSources(node, node.Content(w.src))
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// memberLocation retains actual lexical objects for members and indexed element operations.
func (w *csFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil {
		return tsemitter.LocationAccess{}, false
	}
	object := w.locationObject(node.ChildByFieldName(sourceAccessExpression))
	if object == "" {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID}
	assumption := ""
	switch node.Type() {
	case operationSyntaxMemberAccessExpression:
		if field := node.ChildByFieldName(operationNameField); field != nil {
			location.Field = field.Content(w.src)
		}
	case operationSyntaxElementAccessExpression:
		location.Key = w.elementLocationKey(node.ChildByFieldName(sourceAccessSubscript))
		if !w.arrayObjects[object] {
			location.AliasGroup = w.ownerID
			location.Key = basetypes.ValueKey{}
			assumption = basetypes.ValueAssumptionContainerProtocol
		}
	default:
		return tsemitter.LocationAccess{}, false
	}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: csConditionalLocation(node), Assumption: assumption}, true
}

// elementLocationKey preserves single exact decimal indexes and marks other expressions unknown.
func (w *csFlowWalker) elementLocationKey(node *sitter.Node) basetypes.ValueKey {
	if node != nil && node.Type() == sourceAccessBracketedArgumentList && node.NamedChildCount() == 1 {
		node = csArgumentExpression(node.NamedChild(0))
	}
	if node == nil || node.Type() != sourceAccessIntegerLiteral {
		return basetypes.ValueKey{}
	}
	return valueflow.DecimalIndex(strings.ReplaceAll(node.Content(w.src), "_", ""))
}

// initializeArrayLocations supplies explicit element writes to the shared location state.
func (w *csFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	if expression == nil {
		return
	}
	if expression.Type() == csLocationArrayCreation || expression.Type() == csLocationImplicitArray {
		w.recordArrayObject(target)
		expression = csArrayInitializer(expression)
	}
	if expression == nil || expression.Type() != csLocationArrayInitializer {
		return
	}
	w.recordArrayObject(target)
	for index := 0; index < int(expression.NamedChildCount()); index++ {
		value := expression.NamedChild(index)
		access := tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID, Conditional: csConditionalLocation(value),
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID,
				Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.Itoa(index)}}}
		w.writeLocationValue(access, value)
	}
}

// recordArrayObject distinguishes syntax-proven arrays from arbitrary overloaded indexers.
func (w *csFlowWalker) recordArrayObject(target string) {
	if w.arrayObjects == nil {
		w.arrayObjects = make(map[string]bool)
	}
	w.arrayObjects[w.locationValues().ObjectID(target)] = true
}

// csArrayInitializer selects only an explicit initializer directly owned by an array creation.
func csArrayInitializer(node *sitter.Node) *sitter.Node {
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child.Type() == csLocationArrayInitializer {
			return child
		}
	}
	return nil
}

// writeLocationValue retains native invocation returns for values stored in members or elements.
func (w *csFlowWalker) writeLocationValue(access tsemitter.LocationAccess, value *sitter.Node) {
	if csUnderlyingCallExpression(value) != nil {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.recordCSCallResult(value, target, basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row))
		return
	}
	w.locationValues().Write(access, w.exprSources(value), access.Conditional)
}

// csConditionalLocation preserves enclosing control uncertainty during query-based traversal.
func csConditionalLocation(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case csLocationMethod, csLocationLambda, csLocationAnonymous:
			return false
		case csLocationIf, csLocationFor, csLocationForeach, csLocationWhile, csLocationDo, csLocationSwitch, csLocationTry:
			return true
		}
	}
	return false
}
