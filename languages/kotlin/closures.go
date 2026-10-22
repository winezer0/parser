package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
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
			h.emitKotlinClosureNodes(n.ID, entry.Body, src, em, funcRanges, captures)
		}
	}
}

// emitKotlinClosureNodes visits lambda syntax for the selected emission stage.
func (h *KtHandler) emitKotlinClosureNodes(ownerID string, root *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *funcRange, captures bool) {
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
			if captures {
				h.emitKotlinClosureCaptures(closureID, node, src, filePath, result, em)
			} else {
				result.AddNode(closureNode)
				result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: closureID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved}))
			}
			if body := kotlinFunctionLiteralBody(node); body != nil {
				h.emitKotlinClosureNodes(closureID, body, src, em, funcRanges, captures)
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
func (h *KtHandler) emitKotlinClosureCaptures(closureID string, lambda *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if lambda == nil {
		return
	}
	excluded := collectKotlinLambdaParams(lambda, src)
	locals := make(map[string]bool)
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
		if t == "variable_declaration" {
			for i := 0; i < int(node.NamedChildCount()); i++ {
				child := node.NamedChild(i)
				if child != nil && child.Type() == "simple_identifier" {
					locals[strings.TrimSpace(child.Content(src))] = true
				}
			}
		}
		if t == "simple_identifier" {
			name := strings.TrimSpace(node.Content(src))
			if name == "" || excluded[name] || locals[name] || isKotlinBuiltinName(name) {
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

// collectKotlinLambdaParams lambda lambda
func collectKotlinLambdaParams(lambda *sitter.Node, src []byte) map[string]bool {
	excluded := map[string]bool{"it": true}
	if lambda == nil {
		return excluded
	}
	params := lambda.ChildByFieldName("parameters")
	if params == nil {
		params = kotlinFindChild(lambda, "function_value_parameters")
	}
	if params == nil {
		params = kotlinFindChild(lambda, "lambda_parameters")
	}
	if params == nil {
		return excluded
	}
	for index := 0; index < int(params.NamedChildCount()); index++ {
		child := params.NamedChild(index)
		if child == nil {
			continue
		}
		name := strings.TrimSpace(child.Content(src))
		if idx := strings.Index(name, ":"); idx >= 0 {
			name = name[:idx]
		}
		name = strings.TrimSpace(name)
		if name != "" {
			excluded[name] = true
		}
	}
	return excluded
}

func isKotlinBuiltinName(name string) bool {
	switch name {
	case "it", "this", "super", "null", "true", "false", "println", "print",
		"listOf", "mutableListOf", "setOf", "mapOf":
		return true
	default:
		return false
	}
}
