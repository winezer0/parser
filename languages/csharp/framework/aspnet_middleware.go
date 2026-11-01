package framework

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	csInvocation             = "invocation_expression"
	csMemberAccess           = "member_access_expression"
	csGenericName            = "generic_name"
	csParameter              = "parameter"
	csMethodDeclaration      = "method_declaration"
	csFunctionField          = "function"
	csExpressionField        = "expression"
	csNameField              = "name"
	csTypeField              = "type"
	csParametersField        = "parameters"
	csIdentifier             = "identifier"
	csTypeArgumentList       = "type_argument_list"
	csApplicationBuilderType = "IApplicationBuilder"
	csWebApplicationType     = "WebApplication"
	csUseMiddleware          = "UseMiddleware"
	csUseAuthentication      = "UseAuthentication"
	csUseAuthorization       = "UseAuthorization"
	csMiddlewareProof        = "aspnet_typed_builder_parameter"
)

// emitAspNetMiddleware captures typed Configure pipeline registrations as deployment-scope candidates.
func emitAspNetMiddleware(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	for _, node := range index.Nodes(csInvocation) {
		function := node.ChildByFieldName(csFunctionField)
		if function == nil || function.Type() != csMemberAccess {
			continue
		}
		receiver, name := function.ChildByFieldName(csExpressionField), function.ChildByFieldName(csNameField)
		if receiver == nil || name == nil || receiver.Type() != csIdentifier || !csTypedBuilderParameter(node, receiver.Content(src), src) {
			continue
		}
		expression := csMiddlewareExpression(name, src)
		if expression == "" {
			continue
		}
		line := basetypes.SourceLineFromTreeSitterRow(name.StartPoint().Row)
		em.EmitRouterFact(basetypes.RouterFact{Framework: basetypes.FrameworkASPNet, FrameworkProof: csMiddlewareProof,
			RouterSymbol: receiver.Content(src), Operation: basetypes.RouterOperationGlobal, Line: line,
			Origin: basetypes.OriginASTInferred, ResolutionState: basetypes.RouterResolutionCandidate,
			Participants: []basetypes.RouteParticipant{{Expression: expression, Phase: csUseMiddleware,
				Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred,
				Line: line, Column: basetypes.SourceColumnFromTreeSitterColumn(name.StartPoint().Column)}}})
	}
}

// csMiddlewareExpression extracts a generic middleware type or explicit built-in pipeline registration.
func csMiddlewareExpression(name *sitter.Node, src []byte) string {
	text := name.Content(src)
	if text == csUseAuthentication || text == csUseAuthorization {
		return text
	}
	if name.Type() != csGenericName || !strings.HasPrefix(text, csUseMiddleware+"<") {
		return ""
	}
	for index := 0; index < int(name.NamedChildCount()); index++ {
		child := name.NamedChild(index)
		if child.Type() == csTypeArgumentList && child.NamedChildCount() == 1 {
			return child.NamedChild(0).Content(src)
		}
	}
	return ""
}

// csTypedBuilderParameter excludes arbitrary objects with middleware-shaped method names.
func csTypedBuilderParameter(node *sitter.Node, receiver string, src []byte) bool {
	for method := node.Parent(); method != nil; method = method.Parent() {
		if method.Type() != csMethodDeclaration {
			continue
		}
		parameters := method.ChildByFieldName(csParametersField)
		if parameters == nil {
			return false
		}
		for index := 0; index < int(parameters.NamedChildCount()); index++ {
			parameter := parameters.NamedChild(index)
			if parameter.Type() != csParameter {
				continue
			}
			name, typeNode := parameter.ChildByFieldName(csNameField), parameter.ChildByFieldName(csTypeField)
			if name != nil && typeNode != nil && name.Content(src) == receiver && (typeNode.Content(src) == csApplicationBuilderType || typeNode.Content(src) == csWebApplicationType) {
				return true
			}
		}
		return false
	}
	return false
}
