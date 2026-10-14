package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// NewPHPExtractor creates a new PHP extractor.
func NewPHPExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPhpHandler())
}

// NewPHPExtractorWithOptions creates a PHP extractor with stage options.
func NewPHPExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewPhpHandler(), options)
}

// phpCountArguments counts the named children in call arguments.
func phpCountArguments(argsNode *sitter.Node) *basetypes.ArityRange {
	return arity.CountArguments(argsNode)
}

// phpCaptureFunctionCall captures a function call expression such as greet($name).
func phpCaptureFunctionCall(node *sitter.Node, src []byte) phpDeferredCall {
	name := ""
	if fnNode := node.ChildByFieldName("function"); fnNode != nil {
		name = fnNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	call := phpDeferredCall{
		name:     name,
		line:     int(node.StartPoint().Row) + 1,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
	if key, mechanism, ok := phpDynamicFunctionCall(name, node.Content(src)); ok {
		call.isDynamic = true
		call.dynamicKey = key
		call.dynamicMechanism = mechanism
	}
	return call
}

// phpCaptureMemberCall captures a member method call expression such as $obj->method(...).
func phpCaptureMemberCall(node *sitter.Node, src []byte) phpDeferredCall {
	receiver := ""
	if objNode := node.ChildByFieldName("object"); objNode != nil {
		receiver = objNode.Content(src)
	}
	methodName := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		methodName = nameNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	return phpDeferredCall{
		name:     methodName,
		receiver: receiver,
		line:     int(node.StartPoint().Row) + 1,
		isMember: true,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
}

// phpCaptureScopedCall captures a static call expression such as ClassName::method(...).
func phpCaptureScopedCall(node *sitter.Node, src []byte) phpDeferredCall {
	className := ""
	if scopeNode := node.ChildByFieldName("scope"); scopeNode != nil {
		className = scopeNode.Content(src)
	}
	methodName := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		methodName = nameNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	return phpDeferredCall{
		name:     methodName,
		receiver: className,
		line:     int(node.StartPoint().Row) + 1,
		isMember: true,
		isStatic: true,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
}

// phpCaptureNewExpression captures a constructor expression such as new ClassName(...).
func phpCaptureNewExpression(node *sitter.Node, src []byte) phpDeferredCall {
	className := ""
	var argCount *basetypes.ArityRange
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "name", "qualified_name":
			className = child.Content(src)
		case "arguments":
			argCount = phpCountArguments(child)
		}
	}
	return phpDeferredCall{
		name:     className,
		line:     int(node.StartPoint().Row) + 1,
		isNew:    true,
		node:     node,
		argCount: argCount,
	}
}

// emitPhpCallEdges emits PHP call edges.
func (h *PhpHandler) emitPhpCallEdges(em *tsemitter.NodeEmitter, calls []phpDeferredCall, tenv *phpTypeEnv, src []byte, closures map[string]*sitter.Node) {
	for _, c := range calls {
		callerID := phpAccessOwnerAt(c.node, em.Result, closures)
		if callerID == "" {
			callerID = em.FileID
		}
		if emitPhpDynamicCall(em, c, callerID, src) {
			continue
		}
		var toNode basetypes.ToNode
		switch {
		case c.isNew:
			toNode = basetypes.ToNode{Name: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		case c.isStatic:
			toNode = basetypes.ToNode{TypeName: phpScopedReceiverType(c.node, c.receiver, src, em.Result.ImportBindingFacts), Method: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
		case c.isMember:
			receiverType := phpResolveCallReceiverType(c, tenv, src)
			toNode = basetypes.ToNode{TypeName: phpCallReceiverTarget(receiverType), Method: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = c.argCount
			var edgeMeta map[string]any
			if receiver := phpCallReceiverHint(c.receiver); receiver != "" {
				edgeMeta = map[string]any{basetypes.MetaReceiver: receiver}
			}
			if receiverType != "" {
				if edgeMeta == nil {
					edgeMeta = map[string]any{}
				}
				basetypes.StampReceiverTypeEvidence(edgeMeta, em.Result, receiverType, basetypes.ReceiverEvidenceTyped)
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: edgeMeta})
			em.Result.AddEdge(edge)
			continue
		default:
			toNode = basetypes.ToNode{Name: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindFunction, IsResolved: false}
		}
		toNode.ArgCount = c.argCount
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node})
		if c.isStatic && strings.EqualFold(c.receiver, "static") {
			dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
				Mechanism: basetypes.DynamicMechanismTypeLookup,
				Key:       c.name, KeyKind: basetypes.DynamicKeyUnknown, Receiver: c.receiver,
				FilePath: em.FilePath, Line: c.line,
			})
		}
		em.Result.AddEdge(edge)
	}
}

// phpScopedReceiverType resolves only statically bound PHP scoped call receivers.
func phpScopedReceiverType(site *sitter.Node, receiver string, src []byte, imports []basetypes.ImportBindingFact) string {
	switch strings.ToLower(strings.TrimSpace(receiver)) {
	case "static":
		return "*"
	case "self", "parent":
		for scope := site.Parent(); scope != nil; scope = scope.Parent() {
			if scope.Type() != "class_declaration" {
				continue
			}
			if strings.EqualFold(receiver, "self") {
				if name := scope.ChildByFieldName("name"); name != nil {
					return name.Content(src)
				}
				return "*"
			}
			base := phpFindNamedChild(scope, "base_clause")
			if base != nil && base.NamedChildCount() > 0 {
				return phpImportedAttributeName(base.NamedChild(0).Content(src), imports)
			}
			return "*"
		}
		return "*"
	default:
		return receiver
	}
}

// phpCallReceiverHint preserves explicit non-this receivers for later resolution guards.
func phpCallReceiverHint(receiver string) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" || receiver == "$this" {
		return ""
	}
	return receiver
}

func phpCallReceiverTarget(receiverType string) string {
	if receiverType != "" {
		return receiverType
	}
	return "*"
}

func phpResolveCallReceiverType(c phpDeferredCall, tenv *phpTypeEnv, src []byte) string {
	if c.node == nil {
		return ""
	}
	objNode := c.node.ChildByFieldName("object")
	if objNode == nil {
		return ""
	}
	if receiverType := phpReceiverTypeFromNode(objNode, tenv, src); receiverType != "" {
		return receiverType
	}
	return tenv.lookupAt(strings.TrimSpace(c.receiver), c.node)
}

// phpReceiverTypeFromNode resolves a member-call receiver at its AST occurrence.
func phpReceiverTypeFromNode(node *sitter.Node, tenv *phpTypeEnv, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "object_creation_expression":
		return extractPHPNewClassName(node, src)
	case "variable", "variable_name":
		return tenv.lookupAt(strings.TrimSpace(node.Content(src)), node)
	case "member_access_expression", "nullsafe_member_access_expression":
		return tenv.lookupProperty(phpThisPropertyName(node, src), int(node.StartPoint().Row)+1)
	case "parenthesized_expression":
		if node.NamedChildCount() == 1 {
			return phpReceiverTypeFromNode(node.NamedChild(0), tenv, src)
		}
	}
	return ""
}
