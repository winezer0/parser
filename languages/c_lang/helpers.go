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

func cCallableArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	paramsNode := cFindParameterList(node)
	if paramsNode == nil {
		return nil
	}
	return langutils.CountParameters(paramsNode, src, func(param *sitter.Node, source []byte) langutils.ParameterKind {
		if param == nil {
			return langutils.ParameterIgnored
		}
		kind := strings.ToLower(param.Type())
		if strings.Contains(kind, "variadic") || strings.Contains(param.Content(source), "...") {
			return langutils.ParameterVariadic
		}
		if param.Type() != "parameter_declaration" || cParameterIsVoid(param, source) {
			return langutils.ParameterIgnored
		}
		return langutils.ParameterRequired
	})
}

func cCallArgCount(node *sitter.Node) *basetypes.ArityRange {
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
		return basetypes.ArityPtr(basetypes.ExactArity(count))
	}
	return langutils.CountArguments(args)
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

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

// findEnclosingFunc finds the function containing the given line number.
func findEnclosingFunc(ranges *funcRange, line int) string {
	if ranges == nil {
		return ""
	}
	return ranges.FindEnclosingFunc(line)
}
