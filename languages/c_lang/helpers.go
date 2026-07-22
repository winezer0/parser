package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractCSignature extracts C function signature
func extractCSignature(node *sitter.Node, src []byte) string {
	fullText := node.Content(src)
	idx := strings.Index(fullText, "{")
	if idx > 0 {
		return strings.TrimSpace(fullText[:idx])
	}
	return fullText
}

func cCallableArgCount(node *sitter.Node, src []byte) *int {
	paramsNode := cFindParameterList(node)
	if paramsNode == nil {
		return nil
	}
	count := 0
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		child := paramsNode.NamedChild(index)
		if child == nil || child.Type() != "parameter_declaration" {
			continue
		}
		if cParameterIsVoid(child, src) {
			continue
		}
		count++
	}
	return &count
}

func cCallArgCount(node *sitter.Node) *int {
	if node == nil || node.Type() != "call_expression" {
		return nil
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "argument_list" {
				args = child
				break
			}
		}
	}
	if args == nil {
		count := 0
		return &count
	}
	count := 0
	for index := 0; index < int(args.NamedChildCount()); index++ {
		if args.NamedChild(index) != nil {
			count++
		}
	}
	return &count
}

func cFindParameterList(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if found := cFindParameterList(child); found != nil {
			return found
		}
	}
	return nil
}

func cParameterIsVoid(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		if typeNode.Type() == "primitive_type" {
			return strings.TrimSpace(typeNode.Content(src)) == "void"
		}
		return false
	}
	return node.NamedChildCount() == 1 && node.NamedChild(0) != nil && node.NamedChild(0).Type() == "primitive_type" && strings.TrimSpace(node.NamedChild(0).Content(src)) == "void"
}

// cDeclIsConst checks whether the declaration is const
func cDeclIsConst(decl *sitter.Node, src []byte) bool {
	if decl == nil {
		return false
	}
	for i := 0; i < int(decl.ChildCount()); i++ {
		ch := decl.Child(i)
		if ch != nil && ch.Type() == "type_qualifier" && ch.Content(src) == "const" {
			return true
		}
	}
	return false
}

// funcRange function line range, unified implementation using langutils.FuncRange
type funcRange = langutils.FuncRange

// buildFuncRanges builds a list of function line ranges, delegated to langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc finds the function containing the given line number, delegated to langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}
