package framework

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	javaMethodInvocation      = "method_invocation"
	javaMethodDeclaration     = "method_declaration"
	javaFormalParameter       = "formal_parameter"
	javaNameField             = "name"
	javaObjectField           = "object"
	javaTypeField             = "type"
	javaParametersField       = "parameters"
	javaArgumentsField        = "arguments"
	springAddInterceptors     = "addInterceptors"
	springAddInterceptor      = "addInterceptor"
	springInterceptorRegistry = "InterceptorRegistry"
	springRegistryImport      = "org/springframework/web/servlet/config/annotation/InterceptorRegistry"
	springRegistryWildcard    = "org/springframework/web/servlet/config/annotation/*"
	springInterceptorPhase    = "preHandle"
	springInterceptorProof    = "imported_interceptor_registry_parameter"
)

// emitJavaInterceptor records registry registrations without assuming one deployment container.
func emitJavaInterceptor(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if node.Type() != javaMethodInvocation {
		return
	}
	name, receiver := node.ChildByFieldName(javaNameField), node.ChildByFieldName(javaObjectField)
	if name == nil || receiver == nil || name.Content(src) != springAddInterceptor || !javaInterceptorRegistryParameter(node, receiver.Content(src), src, em.Result.ImportBindingFacts) {
		return
	}
	args := node.ChildByFieldName(javaArgumentsField)
	if args == nil || args.NamedChildCount() == 0 {
		return
	}
	argument := args.NamedChild(0)
	line := basetypes.SourceLineFromTreeSitterRow(argument.StartPoint().Row)
	em.EmitRouterFact(basetypes.RouterFact{Framework: basetypes.FrameworkSpring, FrameworkProof: springInterceptorProof,
		RouterSymbol: receiver.Content(src), Operation: basetypes.RouterOperationGlobal, Line: line,
		Origin: basetypes.OriginASTInferred, ResolutionState: basetypes.RouterResolutionCandidate,
		Participants: []basetypes.RouteParticipant{{Expression: argument.Content(src), Kind: basetypes.RouteParticipantCandidate,
			Role: basetypes.RouteParticipantRoleMiddleware, Phase: springInterceptorPhase, Origin: basetypes.OriginASTInferred,
			Line: line, Column: basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column)}}})
}

// javaInterceptorRegistryParameter validates the framework parameter rather than matching a method name alone.
func javaInterceptorRegistryParameter(node *sitter.Node, receiver string, src []byte, imports []basetypes.ImportBindingFact) bool {
	imported := false
	for _, binding := range imports {
		imported = imported || strings.TrimPrefix(binding.ImportPath, "/") == springRegistryImport || binding.ImportPath == springRegistryWildcard
	}
	if !imported {
		return false
	}
	for method := node.Parent(); method != nil; method = method.Parent() {
		if method.Type() != javaMethodDeclaration {
			continue
		}
		name, parameters := method.ChildByFieldName(javaNameField), method.ChildByFieldName(javaParametersField)
		if name == nil || name.Content(src) != springAddInterceptors || parameters == nil {
			return false
		}
		return javaHasRegistryParameter(parameters, receiver, src)
	}
	return false
}

// javaHasRegistryParameter checks the exact receiver slot and imported registry type.
func javaHasRegistryParameter(parameters *sitter.Node, receiver string, src []byte) bool {
	for index := 0; index < int(parameters.NamedChildCount()); index++ {
		parameter := parameters.NamedChild(index)
		if parameter.Type() != javaFormalParameter {
			continue
		}
		name, typeNode := parameter.ChildByFieldName(javaNameField), parameter.ChildByFieldName(javaTypeField)
		if name != nil && typeNode != nil && name.Content(src) == receiver && typeNode.Content(src) == springInterceptorRegistry {
			return true
		}
	}
	return false
}
