package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/returns"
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
	if key, mechanism, ok := phpDynamicFunctionCall(name, node, src); ok {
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
func (h *PhpHandler) emitPhpCallEdges(em *tsemitter.NodeEmitter, calls []phpDeferredCall, expressions *phpExpressionContext, src []byte, closures map[string]*sitter.Node) {
	for _, call := range calls {
		owner := phpAccessOwnerAt(call.node, em.Result, closures)
		if owner == "" {
			owner = em.FileID
		}
		target, meta := expressions.callTarget(call)
		stampPhpBooleanArguments(meta, call.node, src)
		stampPhpSymbolArguments(meta, call.node, src, expressions)
		meta = returns.MergeReturnUsageMeta(meta, call.node, src, returns.ExplicitReturnUsageSpec)
		proof := dynamicdispatch.SourceCallEvidence{TargetID: target.ID, SourceFile: em.FilePath}
		if !dynamicdispatch.PreferSourceCall(em.Result, proof) && emitPhpDynamicCall(em, call, owner, src, meta) {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: owner, To: target, Kind: basetypes.EdgeCalls, SourceNode: call.node, Line: call.line, Meta: meta}))
	}
}

// phpScopedReceiverType resolves only statically bound PHP scoped call receivers.
func phpScopedReceiverType(site *sitter.Node, receiver string, src []byte) string {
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
				return base.NamedChild(0).Content(src)
			}
			return "*"
		}
		return "*"
	default:
		return receiver
	}
}
