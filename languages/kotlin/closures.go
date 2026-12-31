package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type kotlinClosureStage struct {
	captures bool
	bodies   *functions.FunctionBodyIndex
}

const (
	kotlinLambdaLiteral     = "lambda_literal"
	kotlinLambdaParameters  = "lambda_parameters"
	kotlinLambdaParameter   = "variable_declaration"
	kotlinAnonymousFunction = "anonymous_function"
)

// emitKotlinLambdaFacts emits P0 closure identities before structural edges and captures later.
func (h *KtHandler) emitKotlinLambdaFacts(em *tsemitter.NodeEmitter, src []byte, functionBodies *functions.FunctionBodyIndex, captures bool) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndexWithResolver(root, funcRanges, findKotlinFunctionBody, "function_declaration")
	}
	nodes := result.Nodes
	if result.FileFactIndex != nil {
		nodes = result.FileFactIndex.Functions()
	}
	for _, n := range nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != filePath {
			continue
		}
		entry, ok := functionBodies.ByID[n.ID]
		if ok {
			h.emitKotlinClosureNodes(n.ID, entry.Body, src, em, kotlinClosureStage{captures, functionBodies})
		}
	}
}

// emitKotlinClosureNodes visits lambda syntax for the selected emission stage.
func (h *KtHandler) emitKotlinClosureNodes(ownerID string, root *sitter.Node, src []byte, em *tsemitter.NodeEmitter, stage kotlinClosureStage) {
	filePath := em.FilePath
	result := em.Result
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "function_declaration" || node.Type() == "class_declaration" || node.Type() == "object_declaration" {
			return
		}
		if node.Type() == "lambda_literal" || node.Type() == "anonymous_function" {
			startLine := int(node.StartPoint().Row) + 1
			closureNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine), FilePath: filePath,
				StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
				EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
				Language: basetypes.LanguageKotlin, Meta: map[string]any{basetypes.MetaIsClosure: true},
			})
			closureID := closureNode.ID
			if stage.captures {
				h.emitKotlinClosureCaptures(closureID, node, src, em)
			} else {
				result.AddNode(closureNode)
				result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: closureID, To: result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved}))
				h.emitKotlinFunctionShapeSubGraph(closureID, node, src, em, startLine)
				if body := kotlinFunctionLiteralBody(node); body != nil {
					stage.bodies.ByID[closureID] = functions.FunctionBody{Declaration: node, Body: body, StartLine: startLine}
					stage.bodies.Order = append(stage.bodies.Order, closureID)
				}
			}
			if body := kotlinFunctionLiteralBody(node); body != nil {
				h.emitKotlinClosureNodes(closureID, body, src, em, stage)
			}
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

func kotlinFunctionLiteralBody(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "lambda_literal" {
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "statements" {
				return child
			}
		}
		return nil
	}
	return findKotlinFunctionBody(node)
}

// emitKotlinClosureCaptures EdgeCaptures
func (h *KtHandler) emitKotlinClosureCaptures(closureID string, lambda *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if lambda == nil {
		return
	}
	filePath, result := em.FilePath, em.Result
	body := lambda.ChildByFieldName("body")
	if body == nil {
		body = lambda
	}
	seen := make(map[string]bool)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		t := node.Type()
		if node != body {
			switch t {
			case "lambda_literal", "anonymous_function", "function_declaration", "class_declaration", "object_declaration":
				return
			}
		}
		if t == "simple_identifier" {
			name := strings.TrimSpace(node.Content(src))
			if !kotlinCapturedBinding(node, lambda, name, result) {
				return
			}
			if seen[name] {
				return
			}
			seen[name] = true
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: closureID,
				To:   basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguageKotlin, IsResolved: false},
				Kind: basetypes.EdgeCaptures, SourceFile: filePath, Line: int(node.StartPoint().Row) + 1,
				Origin: basetypes.OriginASTInferred, Meta: map[string]any{basetypes.MetaName: name},
			}))
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(body)
}

// kotlinCapturedBinding selects outer values through the shared lexical identity authority.
func kotlinCapturedBinding(node, lambda *sitter.Node, name string, result *basetypes.ExtractionResult) bool {
	if node == nil || lambda == nil || name == "" || result == nil || result.LexicalIndex == nil {
		return false
	}
	if parent := node.Parent(); parent != nil {
		switch parent.Type() {
		case "navigation_suffix", "variable_declaration", "parameter", "parameter_with_optional_type", "class_parameter":
			return false
		}
	}
	selected := result.LexicalIndex.Lookup(name, kotlinSourcePosition(node))
	binding := selected.Binding
	if binding.Kind != basetypes.LexicalVariable && binding.Kind != basetypes.LexicalParameter && binding.Kind != basetypes.LexicalField {
		return false
	}
	if binding.Implicit || binding.Declaration.Line == 0 {
		return false
	}
	start := kotlinSourcePosition(lambda)
	return binding.Declaration.Line < start.Line || binding.Declaration.Line == start.Line && binding.Declaration.Column < start.Column
}
