package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	phpRouteMemberCall       = "member_call_expression"
	phpRouteScopedCall       = "scoped_call_expression"
	phpRouteObjectField      = "object"
	phpRouteMiddlewareMethod = "middleware"
	phpRouteGroupMethod      = "group"
)

// applyLaravelRouteMiddleware records route-chain and lexically enclosing group registrations.
func applyLaravelRouteMiddleware(route *basetypes.Node, node *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) {
	var participants []basetypes.RouteParticipant
	for current := node; current != nil; {
		outer := current.Parent()
		if outer == nil || outer.Type() != phpRouteMemberCall {
			break
		}
		receiver := outer.ChildByFieldName(phpRouteObjectField)
		if receiver == nil || !receiver.Equal(current) {
			break
		}
		if phpMethodName(outer, src) == phpRouteMiddlewareMethod {
			participants = appendLaravelMiddlewareArguments(participants, outer, src)
		}
		current = outer
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() != phpRouteMemberCall || phpMethodName(parent, src) != phpRouteGroupMethod {
			continue
		}
		participants = append(participants, laravelGroupMiddleware(parent, src, imports)...)
	}
	graphrelations.AppendRouteParticipants(route.Meta, participants)
}

// laravelGroupMiddleware requires a genuine imported Route facade at the root of the group chain.
func laravelGroupMiddleware(group *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) []basetypes.RouteParticipant {
	var calls []*sitter.Node
	current := group.ChildByFieldName(phpRouteObjectField)
	for current != nil && current.Type() == phpRouteMemberCall {
		if phpMethodName(current, src) == phpRouteMiddlewareMethod {
			calls = append(calls, current)
		}
		current = current.ChildByFieldName(phpRouteObjectField)
	}
	if current == nil || current.Type() != phpRouteScopedCall {
		return nil
	}
	scope, method := phpParseScopedCall(current, src)
	if !phpIsLaravelRouteScope(scope, imports) {
		return nil
	}
	if method == phpRouteMiddlewareMethod {
		calls = append(calls, current)
	}
	var participants []basetypes.RouteParticipant
	for _, call := range calls {
		participants = appendLaravelMiddlewareArguments(participants, call, src)
	}
	return participants
}

// appendLaravelMiddlewareArguments retains array and dynamic expressions without guessing aliases.
func appendLaravelMiddlewareArguments(participants []basetypes.RouteParticipant, call *sitter.Node, src []byte) []basetypes.RouteParticipant {
	args := phpCallArgs(call)
	if args == nil {
		return participants
	}
	for index := 0; index < int(args.NamedChildCount()); index++ {
		argument := args.NamedChild(index)
		participants = append(participants, basetypes.RouteParticipant{Expression: argument.Content(src), Phase: phpRouteMiddlewareMethod,
			Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred,
			Line: basetypes.SourceLineFromTreeSitterRow(argument.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column)})
	}
	return participants
}
