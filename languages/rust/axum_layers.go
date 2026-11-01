package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	axumFieldExpression  = "field_expression"
	axumCallExpression   = "call_expression"
	axumReceiverField    = "value"
	axumFunctionField    = "function"
	axumMemberField      = "field"
	axumArgumentsField   = "arguments"
	axumLayerMethod      = "layer"
	axumRouteLayerMethod = "route_layer"
)

// applyAxumLayers records layers applied to this already registered route in a single AST chain.
func applyAxumLayers(route *basetypes.Node, call *sitter.Node, src []byte) {
	var participants []basetypes.RouteParticipant
	for current := call; current != nil; {
		member := current.Parent()
		if member == nil || member.Type() != axumFieldExpression {
			break
		}
		receiver := member.ChildByFieldName(axumReceiverField)
		outer := member.Parent()
		if receiver == nil || !receiver.Equal(current) || outer == nil || outer.Type() != axumCallExpression {
			break
		}
		name := member.ChildByFieldName(axumMemberField)
		args := outer.ChildByFieldName(axumArgumentsField)
		if name != nil && args != nil && args.NamedChildCount() > 0 && (name.Content(src) == axumLayerMethod || name.Content(src) == axumRouteLayerMethod) {
			argument := args.NamedChild(0)
			participants = append(participants, basetypes.RouteParticipant{
				Expression: argument.Content(src), Property: name.Content(src), Phase: name.Content(src),
				Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleMiddleware,
				Origin: basetypes.OriginASTInferred, Position: basetypes.ParameterIndexFromZeroBased(len(participants)),
				Line: basetypes.SourceLineFromTreeSitterRow(argument.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column),
			})
		}
		current = outer
	}
	graphrelations.AppendRouteParticipants(route.Meta, participants)
}
