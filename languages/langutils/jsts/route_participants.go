package jsts

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	routeArgumentsField   = "arguments"
	routeIdentifier       = "identifier"
	routeMember           = "member_expression"
	routeSubscript        = "subscript_expression"
	routeObject           = "object"
	routeArray            = "array"
	routeSpread           = "spread_element"
	routePair             = "pair"
	routeKey              = "key"
	routeValue            = "value"
	routeShorthand        = "shorthand_property_identifier"
	routeHandler          = "handler"
	routeOnRequest        = "onRequest"
	routePreParsing       = "preParsing"
	routePreValidation    = "preValidation"
	routePreHandler       = "preHandler"
	routePreSerialization = "preSerialization"
	routeOnSend           = "onSend"
	routeOnResponse       = "onResponse"
	routeOnTimeout        = "onTimeout"
	routeOnError          = "onError"
	routeOnRequestAbort   = "onRequestAbort"
	routeComment          = "comment"
	routeComma            = ","
	routeMethodDefinition = "method_definition"
	routeName             = "name"
	routeComputedKey      = "computed_property_name"
)

// RouteArguments retains all post-path arguments without asserting runtime roles.
func RouteArguments(call *sitter.Node, src []byte) []basetypes.RouteParticipant {
	if call == nil {
		return nil
	}
	args := routeNamedChildren(call.ChildByFieldName(routeArgumentsField))
	if len(args) == 0 {
		return nil
	}
	var result []basetypes.RouteParticipant
	for index := 1; index < len(args); index++ {
		result = append(result, routeParticipant(args[index], src, basetypes.RouteParticipantRoleUnknown, index))
	}
	return result
}

// FastifyRouteParticipants retains local hook fields, handler fields and unresolved spreads.
func FastifyRouteParticipants(call *sitter.Node, src []byte) []basetypes.RouteParticipant {
	if call == nil {
		return nil
	}
	args := routeNamedChildren(call.ChildByFieldName(routeArgumentsField))
	if len(args) == 0 {
		return nil
	}
	if first := args[0]; first.Type() == routeObject {
		return fastifyObjectParticipants(first, src)
	}
	var result []basetypes.RouteParticipant
	for index := 1; index < len(args); index++ {
		arg := args[index]
		if arg.Type() == routeObject {
			result = append(result, fastifyObjectParticipants(arg, src)...)
			continue
		}
		role := basetypes.RouteParticipantRoleUnknown
		if index == len(args)-1 && index <= 2 && arg.Type() != routeSpread {
			role = basetypes.RouteParticipantRoleHandler
		}
		result = append(result, routeParticipant(arg, src, role, index))
	}
	return result
}

// fastifyObjectParticipants preserves source field order, which is not hook execution order.
func fastifyObjectParticipants(object *sitter.Node, src []byte) []basetypes.RouteParticipant {
	var result []basetypes.RouteParticipant
	for index := 0; index < int(object.NamedChildCount()); index++ {
		field := object.NamedChild(index)
		if field.Type() == routeSpread {
			result = append(result, routeParticipant(field, src, basetypes.RouteParticipantRoleUnknown, 0))
			continue
		}
		key, value := field.ChildByFieldName(routeKey), field.ChildByFieldName(routeValue)
		if field.Type() == routeShorthand {
			key, value = field, field
		}
		if field.Type() == routeMethodDefinition {
			key, value = field.ChildByFieldName(routeName), field
		}
		if key == nil || value == nil {
			continue
		}
		if key.Type() == routeComputedKey {
			result = append(result, routeParticipant(field, src, basetypes.RouteParticipantRoleUnknown, 0))
			continue
		}
		name := strings.Trim(key.Content(src), "\"'")
		role := fastifyFieldRole(name)
		if role == "" {
			continue
		}
		start := len(result)
		result = appendFastifyField(result, value, src, role)
		for item := start; item < len(result); item++ {
			result[item].Property = name
		}
	}
	return result
}

// appendFastifyField retains arrays including duplicate hooks and unknown expansions.
func appendFastifyField(result []basetypes.RouteParticipant, value *sitter.Node, src []byte, role string) []basetypes.RouteParticipant {
	if value.Type() != routeArray {
		return append(result, routeParticipant(value, src, role, 0))
	}
	position := 0
	for index := 0; index < int(value.ChildCount()); index++ {
		child := value.Child(index)
		if child.Type() == routeComma {
			position++
			continue
		}
		if !child.IsNamed() || child.Type() == routeComment {
			continue
		}
		childRole := role
		if child.Type() == routeSpread {
			childRole = basetypes.RouteParticipantRoleUnknown
		}
		result = append(result, routeParticipant(child, src, childRole, basetypes.ParameterIndexFromZeroBased(position)))
	}
	return result
}

// routeNamedChildren excludes comments from syntactic argument positions.
func routeNamedChildren(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	var result []*sitter.Node
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child.Type() != routeComment {
			result = append(result, child)
		}
	}
	return result
}

// fastifyFieldRole recognizes registration fields without proving hook effectiveness.
func fastifyFieldRole(name string) string {
	switch name {
	case routeHandler:
		return basetypes.RouteParticipantRoleHandler
	case routeOnRequest, routePreParsing, routePreValidation, routePreHandler, routePreSerialization, routeOnSend, routeOnResponse, routeOnTimeout, routeOnError, routeOnRequestAbort:
		return basetypes.RouteParticipantRoleMiddleware
	}
	return ""
}

// routeParticipant maps a syntax node to source evidence.
func routeParticipant(node *sitter.Node, src []byte, role string, position int) basetypes.RouteParticipant {
	kind := basetypes.RouteParticipantUnknown
	switch node.Type() {
	case routeIdentifier, routeMember, routeSubscript:
		kind = basetypes.RouteParticipantArgument
	}
	return basetypes.RouteParticipant{Expression: strings.TrimSpace(node.Content(src)), Kind: kind, Role: role, Position: position, Origin: basetypes.OriginASTInferred,
		Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
}
