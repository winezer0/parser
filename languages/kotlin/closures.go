package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinLambdaCaptures 鎵弿鍑芥暟浣撲腑鐨?lambda_literal 闂寘锛屽彂灏勶細
//   - KindClosure 鑺傜偣锛堝惈 is_closure meta锛?
//   - EdgeMemberOf 鎸囧悜澶栭儴鍑芥暟
//   - EdgeCaptures 鎹曡幏鐨勫閮ㄥ彉閲?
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
		h.emitKotlinClosureNodes(n.ID, root, src, em, funcRanges)
	}
}

// emitKotlinClosureNodes 閬嶅巻鎸囧畾鍑芥暟鑼冨洿鍐呯殑 lambda_literal 骞跺彂灏勯棴鍖呰妭鐐?
func (h *KtHandler) emitKotlinClosureNodes(ownerID string, root *sitter.Node, src []byte, em *basetypes.NodeEmitter, funcRanges []funcRange) {
	filePath := em.FilePath
	result := em.Result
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
			closureNode := &basetypes.Node{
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
			closureNode = em.PrepareNode(closureNode)
			closureID := closureNode.ID
			result.AddNode(closureNode)
			edge := &basetypes.Edge{
				From:       closureID,
				To:         ownerID,
				Kind:       basetypes.EdgeMemberOf,
				SourceFile: filePath,
				Line:       startLine,
				Origin:     basetypes.OriginASTResolved,
			}
			result.AddEdge(em.PrepareEdge(edge))
			h.emitKotlinClosureCaptures(closureID, node, src, filePath, result, em.Context)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// emitKotlinClosureCaptures 妫€娴嬮棴鍖呬腑鐨勮嚜鐢卞彉閲忓苟鍙戝皠 EdgeCaptures
func (h *KtHandler) emitKotlinClosureCaptures(closureID string, lambda *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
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
				To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}, pc),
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

// collectKotlinLambdaParams 鏀堕泦 lambda 琛ㄨ揪寮忓弬鏁板悕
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
