package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const goRouteArgumentComment = "comment"
const goRouteVariadicArgument = "variadic_argument"
const goRouteArgumentsField = "arguments"

// goRouterMiddlewareArguments preserves composition arguments without proving execution.
func goRouterMiddlewareArguments(call *sitter.Node, src []byte, operation, framework string) []basetypes.RouteParticipant {
	first := 0
	switch operation {
	case basetypes.RouterOperationGroup:
		first = 1
	case basetypes.RouterOperationUse, basetypes.RouterOperationWith:
	default:
		return nil
	}
	args := call.ChildByFieldName(goRouteArgumentsField)
	if args == nil {
		return nil
	}
	var result []basetypes.RouteParticipant
	position := 0
	for index := 0; index < int(args.NamedChildCount()); index++ {
		arg := args.NamedChild(index)
		if arg.Type() == goRouteArgumentComment {
			continue
		}
		position++
		if position <= first || framework == basetypes.FrameworkChi && operation == basetypes.RouterOperationGroup {
			continue
		}
		kind := basetypes.RouteParticipantArgument
		if arg.Type() == goRouteVariadicArgument {
			kind = basetypes.RouteParticipantUnknown
		}
		result = append(result, basetypes.RouteParticipant{
			Expression: arg.Content(src), Registration: operation,
			Kind: kind, Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred,
			Position: position - first, Line: basetypes.SourceLineFromTreeSitterRow(arg.StartPoint().Row),
			Column: basetypes.SourceColumnFromTreeSitterColumn(arg.StartPoint().Column),
		})
	}
	return result
}

// goRouteRegistrationArguments retains syntax independently of legacy named candidates.
func goRouteRegistrationArguments(call *sitter.Node, src []byte, framework, method string) []basetypes.RouteParticipant {
	args := call.ChildByFieldName(goRouteArgumentsField)
	if args == nil {
		return nil
	}
	first := 1
	if framework == basetypes.FrameworkGin && method == "Handle" || framework == basetypes.FrameworkChi && method == "Method" {
		first = 2
	}
	var result []basetypes.RouteParticipant
	argumentIndex := -1
	for index := 0; index < int(args.NamedChildCount()); index++ {
		arg := args.NamedChild(index)
		if arg.Type() == goRouteArgumentComment {
			continue
		}
		argumentIndex++
		if argumentIndex < first {
			continue
		}
		kind, role := basetypes.RouteParticipantArgument, basetypes.RouteParticipantRoleUnknown
		if arg.Type() == goRouteVariadicArgument {
			kind = basetypes.RouteParticipantUnknown
		} else {
			role = goRegistrationArgumentRole(framework, argumentIndex == first)
		}
		result = append(result, basetypes.RouteParticipant{
			Expression: arg.Content(src), Kind: kind, Role: role, Origin: basetypes.OriginASTInferred,
			Position: basetypes.ParameterIndexFromZeroBased(argumentIndex - first),
			Line:     basetypes.SourceLineFromTreeSitterRow(arg.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(arg.StartPoint().Column),
		})
	}
	return result
}

// goRegistrationArgumentRole uses signature roles rather than middleware execution assumptions.
func goRegistrationArgumentRole(framework string, first bool) string {
	switch framework {
	case basetypes.FrameworkEcho:
		if first {
			return basetypes.RouteParticipantRoleHandler
		}
		return basetypes.RouteParticipantRoleMiddleware
	case basetypes.FrameworkChi, basetypes.FrameworkNetHTTP:
		if first {
			return basetypes.RouteParticipantRoleHandler
		}
	}
	return basetypes.RouteParticipantRoleUnknown
}
