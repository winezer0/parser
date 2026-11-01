package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	pyLifecycleDecorator      = "decorator"
	pyLifecycleAttribute      = "attribute"
	pyLifecycleCall           = "call"
	pyLifecycleFunctionField  = "function"
	pyLifecycleArgumentsField = "arguments"
	pyLifecycleObjectField    = "object"
	pyLifecycleAttributeField = "attribute"
	pyLifecycleIdentifier     = "identifier"
	pyBeforeRequest           = "before_request"
	pyAfterRequest            = "after_request"
	pyTeardownRequest         = "teardown_request"
	pyHTTPMiddleware          = "middleware"
	pyAddMiddleware           = "add_middleware"
	pyLifecycleProof          = "imported_constructor_lifecycle"
	pyFlaskImport             = "flask"
	pyFastAPIImport           = "fastapi"
	pyFlaskType               = "Flask"
	pyBlueprintType           = "Blueprint"
	pyFastAPIType             = "FastAPI"
	pyAPIRouterType           = "APIRouter"
)

// emitPyLifecycleFacts extracts actual decorator and middleware-call AST registrations.
func emitPyLifecycleFacts(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	for _, decorator := range index.Nodes(pyLifecycleDecorator) {
		expression := decorator.NamedChild(0)
		if expression == nil {
			continue
		}
		if expression.Type() == pyLifecycleCall {
			expression = expression.ChildByFieldName(pyLifecycleFunctionField)
		}
		framework, receiver, phase := pyLifecycleReceiver(expression, src, em.Result.ImportBindingFacts)
		if framework == "" || !pyLifecycleDecoratorMatches(framework, phase) {
			continue
		}
		name := pyDecoratorHandlerName(decorator, src)
		if name == "" {
			continue
		}
		emitPyLifecycleRegistration(em, expression, basetypes.RouterFact{Framework: framework, RouterSymbol: receiver}, basetypes.RouteParticipant{Expression: name, Phase: phase})
	}
	for _, call := range index.Nodes(pyLifecycleCall) {
		framework, receiver, phase := pyLifecycleReceiver(call.ChildByFieldName(pyLifecycleFunctionField), src, em.Result.ImportBindingFacts)
		if framework != basetypes.FrameworkFastAPI || phase != pyAddMiddleware {
			continue
		}
		args := call.ChildByFieldName(pyLifecycleArgumentsField)
		if args == nil || args.NamedChildCount() == 0 {
			continue
		}
		argument := args.NamedChild(0)
		emitPyLifecycleRegistration(em, argument, basetypes.RouterFact{Framework: framework, RouterSymbol: receiver}, basetypes.RouteParticipant{Expression: argument.Content(src), Phase: phase})
	}
}

// pyLifecycleDecoratorMatches keeps supported phases explicit without treating them as controls.
func pyLifecycleDecoratorMatches(framework, phase string) bool {
	if framework == basetypes.FrameworkFlask {
		return phase == pyBeforeRequest || phase == pyAfterRequest || phase == pyTeardownRequest
	}
	return framework == basetypes.FrameworkFastAPI && phase == pyHTTPMiddleware
}

// pyLifecycleReceiver requires a local constructor backed by a matching import identity.
func pyLifecycleReceiver(attribute *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) (string, string, string) {
	if attribute == nil || attribute.Type() != pyLifecycleAttribute {
		return "", "", ""
	}
	receiver, member := attribute.ChildByFieldName(pyLifecycleObjectField), attribute.ChildByFieldName(pyLifecycleAttributeField)
	if receiver == nil || receiver.Type() != pyLifecycleIdentifier || member == nil {
		return "", "", ""
	}
	typeName, _ := pyLocalReceiverTypeAt(receiver, src, receiver.Content(src))
	for _, binding := range imports {
		if binding.LocalName != typeName || binding.StartLine > basetypes.SourceLineFromTreeSitterRow(receiver.StartPoint().Row) {
			continue
		}
		if binding.ImportPath == pyFlaskImport && (binding.ImportedName == pyFlaskType || binding.ImportedName == pyBlueprintType) {
			return basetypes.FrameworkFlask, receiver.Content(src), member.Content(src)
		}
		if binding.ImportPath == pyFastAPIImport && (binding.ImportedName == pyFastAPIType || binding.ImportedName == pyAPIRouterType) {
			return basetypes.FrameworkFastAPI, receiver.Content(src), member.Content(src)
		}
	}
	return "", "", ""
}

// emitPyLifecycleRegistration retains unresolved callbacks with their exact source phase.
func emitPyLifecycleRegistration(em *tsemitter.NodeEmitter, node *sitter.Node, fact basetypes.RouterFact, participant basetypes.RouteParticipant) {
	fact.Operation, fact.FrameworkProof = basetypes.RouterOperationUse, pyLifecycleProof
	fact.Line = basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	fact.Origin, fact.ResolutionState = basetypes.OriginASTInferred, basetypes.RouterResolutionCandidate
	participant.Line, participant.Column = fact.Line, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	participant.Kind, participant.Role, participant.Origin = basetypes.RouteParticipantCandidate, basetypes.RouteParticipantRoleMiddleware, basetypes.OriginASTInferred
	participant.Position = basetypes.ParameterIndexFromZeroBased(0)
	fact.Participants = []basetypes.RouteParticipant{participant}
	em.EmitRouterFact(fact)
}
