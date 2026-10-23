package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// phpExpressionsForContext returns the one projection context created during P0.
func phpExpressionsForContext(ctx *basetypes.HandlerCtx, root *tsitter.Node, source []byte) *phpExpressionContext {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey); ok && hc != nil {
			return hc.expressions
		}
	}
	return nil
}

// phpIsTypeScope identifies callable syntax boundaries without selecting declarations.
func phpIsTypeScope(node *tsitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
		return true
	}
	return false
}

// phpNodeEndLine adapts a syntax extent to the project source contract.
func phpNodeEndLine(node *tsitter.Node) int {
	if node == nil {
		return 0
	}
	return basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row)
}

// extractPHPNewClassName preserves qualified class spelling for the canonical type query.
func extractPHPNewClassName(node *tsitter.Node, source []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "name" || child.Type() == "qualified_name" || child.Type() == "relative_name" {
			return strings.TrimSpace(child.Content(source))
		}
	}
	return ""
}

// phpNormalizeClassName keeps qualified type identity and rejects composite dispatch guesses.
func phpNormalizeClassName(raw string) string {
	raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "?"))
	if strings.ContainsAny(raw, "|&") {
		return ""
	}
	return strings.TrimPrefix(raw, "\\")
}
