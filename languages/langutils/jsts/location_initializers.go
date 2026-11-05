package jsts

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const locationComment = "comment"

// initialize records actual literal writes using the same allocation as subsequent property reads.
func (flow *LocationFlow) initialize(target string, expression *sitter.Node, conditional bool) {
	if flow.sources == nil {
		return
	}
	switch expression.Type() {
	case bindingObject:
		for index := 0; index < int(expression.NamedChildCount()); index++ {
			flow.initializeProperty(target, expression.NamedChild(index), conditional)
		}
	case bindingArray:
		flow.initializeArray(target, expression, conditional)
	}
}

// initializeProperty keeps exact object keys and marks spread/computed properties uncertain.
func (flow *LocationFlow) initializeProperty(target string, property *sitter.Node, conditional bool) {
	key := basetypes.ValueKey{}
	value := property
	switch property.Type() {
	case routePair:
		key = jsLocationKey(property.ChildByFieldName(routeKey), flow.source)
		if name := property.ChildByFieldName(routeKey); name != nil && name.Type() == sourceAccessPropertyIdentifier {
			key = basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: name.Content(flow.source)}
		}
		value = property.ChildByFieldName(bindingValue)
	case routeShorthand:
		key = basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: property.Content(flow.source)}
	case bindingSpread:
	default:
		return
	}
	flow.initializeValue(tsemitter.LocationAccess{Node: property, OwnerID: flow.owner, Conditional: conditional, Location: valueflow.Location{ObjectID: flow.values.ObjectID(target), OwnerID: flow.owner, Key: key}}, value)
}

// initializeArray preserves holes and unknown positions following a spread element.
func (flow *LocationFlow) initializeArray(target string, array *sitter.Node, conditional bool) {
	position, unknown := 0, false
	for index := 0; index < int(array.ChildCount()); index++ {
		value := array.Child(index)
		if value.Type() == bindingComma {
			position++
			continue
		}
		if !value.IsNamed() || value.Type() == locationComment {
			continue
		}
		unknown = unknown || value.Type() == bindingSpread
		key := basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: strconv.Itoa(position)}
		if unknown {
			key = basetypes.ValueKey{}
		}
		flow.initializeValue(tsemitter.LocationAccess{Node: value, OwnerID: flow.owner, Conditional: conditional, Location: valueflow.Location{ObjectID: flow.values.ObjectID(target), OwnerID: flow.owner, Key: key}}, value)
	}
}

// initializeValue shares stored-expression emission between initializers and assignments.
func (flow *LocationFlow) initializeValue(access tsemitter.LocationAccess, value *sitter.Node) {
	if value == nil {
		return
	}
	if flow.bindCall != nil {
		target := flow.values.ValueNode(access, basetypes.ValueAccessWrite)
		if flow.bindCall(value, target) {
			flow.values.Write(access, nil, access.Conditional)
			return
		}
	}
	sources := flow.sources(value)
	if value.Type() == routeShorthand {
		sources = flow.resolve(value.Content(flow.source))
	}
	flow.values.Write(access, sources, access.Conditional || access.Location.Key.Identity() == "")
}
