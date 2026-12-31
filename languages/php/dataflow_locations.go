package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	phpMemberAccess         = "member_access_expression"
	phpNullsafeMemberAccess = "nullsafe_member_access_expression"
	phpVariableName         = "variable_name"
	phpObjectField          = "object"
	phpNameField            = "name"
	phpIfStatement          = "if_statement"
	phpForStatement         = "for_statement"
	phpForeachStatement     = "foreach_statement"
	phpWhileStatement       = "while_statement"
	phpDoStatement          = "do_statement"
	phpSwitchStatement      = "switch_statement"
	phpTryStatement         = "try_statement"
)

// phpConditionalLocation selects control scopes requiring weak memory updates.
func phpConditionalLocation(node *sitter.Node) bool {
	switch node.Type() {
	case phpIfStatement, phpForStatement, phpForeachStatement, phpWhileStatement, phpDoStatement, phpSwitchStatement, phpTryStatement, "nullsafe_member_call_expression":
		return true
	}
	return false
}

func phpLoopLocation(node *sitter.Node) bool {
	switch node.Type() {
	case phpForStatement, phpForeachStatement, phpWhileStatement, phpDoStatement:
		return true
	}
	return false
}

// locationValues initializes the shared bounded state without duplicating value emission.
func (w *phpFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
		w.arrayObjects = map[string]bool{}
	}
	return w.locations
}

// locationObject follows lexical object references rather than declared field names.
func (w *phpFlowWalker) locationObject(node *sitter.Node) string {
	if node == nil || node.Type() != phpVariableName {
		return ""
	}
	ids := w.selectedSources(node)
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// bindLocationObject retains PHP object-reference assignment identities.
func (w *phpFlowWalker) bindLocationObject(target string, expression *sitter.Node) {
	if expression == nil {
		return
	}
	values := w.locationValues()
	source := w.locationObject(expression)
	if w.arrayObjects[source] {
		values.BindCopyObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
		w.arrayObjects[values.ObjectID(target)] = true
		values.ReportBudget(tsemitter.LocationAccess{Node: expression, OwnerID: w.ownerID})
		return
	}
	values.BindConditionalObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
	if w.mode == phpFlowFull && phpUnderlyingCall(expression) != nil {
		if w.opaqueObjects == nil {
			w.opaqueObjects = make(map[string]bool)
		}
		w.opaqueObjects[values.ObjectID(target)] = true
	}
	w.initializeArrayLocations(target, expression)
}

// memberLocation adapts only statically named properties on bound lexical receivers.
func (w *phpFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{OwnerID: w.ownerID}
	switch node.Type() {
	case phpMemberAccess, phpNullsafeMemberAccess:
		location.ObjectID = w.locationObject(node.ChildByFieldName(phpObjectField))
		name := node.ChildByFieldName(phpNameField)
		if name == nil || name.Type() != phpNameField {
			return tsemitter.LocationAccess{}, false
		}
		location.Field = name.Content(w.src)
	case operationSyntaxSubscriptExpression:
		location.ObjectID = w.locationObject(node.NamedChild(0))
		location.Key = phpLocationKey(node.NamedChild(1), w.src)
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
