package jsts

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	routerUseMethod       = "use"
	routerHookMethod      = "addHook"
	routerMiddlewareProof = "receiver_registration"
	staticString          = "string"
	routerFunctionField   = "function"
	routerPropertyField   = "property"
)

// RouterMiddlewareFact extracts a registration after the caller proves its framework receiver.
func RouterMiddlewareFact(call *sitter.Node, src []byte, framework string) (basetypes.RouterFact, bool) {
	if call == nil {
		return basetypes.RouterFact{}, false
	}
	function := call.ChildByFieldName(routerFunctionField)
	if function == nil || function.Type() != routeMember {
		return basetypes.RouterFact{}, false
	}
	object, property := function.ChildByFieldName(routeObject), function.ChildByFieldName(routerPropertyField)
	if object == nil || property == nil {
		return basetypes.RouterFact{}, false
	}
	method := property.Content(src)
	if method != routerUseMethod && !(method == routerHookMethod && framework == basetypes.FrameworkFastify) {
		return basetypes.RouterFact{}, false
	}
	args := routeNamedChildren(call.ChildByFieldName(routeArgumentsField))
	first, propertyName := 0, ""
	if len(args) > 0 && args[0].Type() == staticString {
		first = 1
		propertyName = strings.Trim(args[0].Content(src), "'\"")
	}
	fact := basetypes.RouterFact{Framework: framework, FrameworkProof: routerMiddlewareProof,
		RouterSymbol: object.Content(src), Operation: basetypes.RouterOperationUse,
		Line:   basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		Origin: basetypes.OriginASTInferred, ResolutionState: basetypes.RouterResolutionCandidate}
	for index := first; index < len(args); index++ {
		participant := routeParticipant(args[index], src, basetypes.RouteParticipantRoleMiddleware, basetypes.ParameterIndexFromZeroBased(index-first))
		participant.Property = propertyName
		if method == routerUseMethod {
			participant.ScopePath = propertyName
		} else {
			participant.Phase = propertyName
		}
		participant.Registration = basetypes.RouterOperationUse
		fact.Participants = append(fact.Participants, participant)
	}
	return fact, len(fact.Participants) > 0
}

// EmitRouterMiddlewareFact preserves occurrence identity and original registration coordinates.
func EmitRouterMiddlewareFact(fact basetypes.RouterFact, em *tsemitter.NodeEmitter, language string) {
	em.EmitRouterFact(fact)
}
