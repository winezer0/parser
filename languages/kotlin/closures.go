package kotlin

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinLambdaCaptures 扫描函数体中的 lambda_literal 闭包，发射：
//   - KindClosure 节点（含 is_closure meta）
//   - EdgeMemberOf 指向外部函数
//   - EdgeCaptures 捕获的外部变量
func (h *KtHandler) emitKotlinLambdaCaptures(em *basetypes.NodeEmitter, src []byte) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != filePath {
			continue
		}
		h.emitKotlinClosureNodes(n.ID, n.StartLine, root, src, filePath, result, funcRanges)
	}
}

// emitKotlinClosureNodes 遍历指定函数范围内的 lambda_literal 并发射闭包节点
func (h *KtHandler) emitKotlinClosureNodes(ownerID string, ownerStartLine int, root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
	idx := 0
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "lambda_literal" {
			callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
			if callerID != ownerID {
				return
			}
			startLine := int(node.StartPoint().Row) + 1
			offset := startLine
			if ownerStartLine > 0 {
				offset = startLine - ownerStartLine + 1
			}
			closureID := ownerID + "#closure@+" + strconv.Itoa(offset)
			if idx > 0 {
				closureID += "#" + strconv.Itoa(idx)
			}
			idx++
			closureNode := &basetypes.Node{
				ID:        closureID,
				Kind:      basetypes.KindClosure,
				Name:      basetypes.MakeClosureName(startLine),
				FilePath:  filePath,
				StartLine: startLine,
				StartCol:  int(node.StartPoint().Column),
				EndLine:   int(node.EndPoint().Row) + 1,
				EndCol:    int(node.EndPoint().Column),
				Language:  basetypes.LanguageKotlin,
				Meta:      map[string]any{basetypes.MetaIsClosure: true},
			}
			result.AddNode(closureNode)
			edge := &basetypes.Edge{
				From:       closureID,
				To:         ownerID,
				Kind:       basetypes.EdgeMemberOf,
				SourceFile: filePath,
				Line:       startLine,
				Origin:     basetypes.OriginASTResolved,
			}
			result.AddEdge(edge)
			h.emitKotlinClosureCaptures(closureID, node, src, filePath, result)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// emitKotlinClosureCaptures 检测闭包中的自由变量并发射 EdgeCaptures
func (h *KtHandler) emitKotlinClosureCaptures(closureID string, lambda *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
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
			case "lambda_literal", "function_declaration", "class_declaration", "object_declaration":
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
			edge := &basetypes.Edge{
				From:       closureID,
				To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}.ToNodeID(),
				Kind:       basetypes.EdgeCaptures,
				SourceFile: filePath,
				Line:       int(node.StartPoint().Row) + 1,
				Origin:     basetypes.OriginASTInferred,
				Meta:       map[string]any{basetypes.MetaName: name},
			}
			result.AddEdge(edge)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(body)
}

// collectKotlinLambdaParams 收集 lambda 表达式参数名
func collectKotlinLambdaParams(lambda *sitter.Node, src []byte) map[string]bool {
	excluded := map[string]bool{"it": true}
	if lambda == nil {
		return excluded
	}
	params := lambda.ChildByFieldName("parameters")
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
