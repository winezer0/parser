package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	ktLocationIdentifier = "simple_identifier"
	ktLocationIf         = "if_expression"
	ktLocationWhen       = "when_expression"
	ktLocationFor        = "for_statement"
	ktLocationWhile      = "while_statement"
	ktLocationDoWhile    = "do_while_statement"
	ktLocationTry        = "try_expression"
)

// kotlinConditionalLocation selects grammar scopes that require weak updates.
func kotlinConditionalLocation(node *sitter.Node) bool {
	switch node.Type() {
	case ktLocationIf, ktLocationWhen, ktLocationFor, ktLocationWhile, ktLocationDoWhile, ktLocationTry:
		return true
	}
	return false
}

// locationValues uses the shared bounded state and reference-identity implementation.
func (w *ktFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// locationObject resolves a single lexical receiver without global type matching.
func (w *ktFlowWalker) locationObject(node *sitter.Node) string {
	if node == nil || node.Type() != ktLocationIdentifier {
		return ""
	}
	ids := w.scope.bindings[node.Content(w.src)]
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// memberLocation reuses the Kotlin grammar's existing assignment-access decomposition.
func (w *ktFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if access, ok := w.indexedLocation(node); ok {
		return access, true
	}
	parts := w.extractKotlinAssignFieldAccess(node)
	object := w.locationObject(parts.receiver)
	if object == "" || parts.fieldName == "" {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: parts.fieldName}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0}, true
}

// indexedLocation retains native indexed operations without guessing a standard-library factory binding.
func (w *ktFlowWalker) indexedLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil || (node.Type() != operationSyntaxIndexingExpression && node.Type() != sourceAccessDirectlyAssignableExpression) || node.NamedChildCount() != 2 {
		return tsemitter.LocationAccess{}, false
	}
	suffix := node.NamedChild(1)
	if suffix.Type() != sourceAccessIndexingSuffix {
		return tsemitter.LocationAccess{}, false
	}
	object := w.locationObject(node.NamedChild(0))
	if object == "" {
		return tsemitter.LocationAccess{}, false
	}
	// Source-operation facts retain the written selector; storage identity requires a proven get/set contract.
	location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID, AliasGroup: w.ownerID}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
		Assumption: basetypes.ValueAssumptionContainerProtocol}, true
}

// writeLocationValue binds stored invocation results to the actual write operation.
func (w *ktFlowWalker) writeLocationValue(access tsemitter.LocationAccess, expression *sitter.Node) {
	if ktUnderlyingCallExpression(expression) != nil {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.recordKotlinCallResult(expression, target, basetypes.SourceLineFromTreeSitterRow(expression.StartPoint().Row))
		return
	}
	w.locationValues().Write(access, w.exprSources(expression), access.Conditional)
}
