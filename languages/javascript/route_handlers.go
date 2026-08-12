package javascript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// jsRouteHandlers extracts named middleware and handler expressions after a route path.
func jsRouteHandlers(callExpr *sitter.Node, src []byte) []string {
	if callExpr == nil {
		return nil
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return nil
	}
	var handlers []string
	for i := 1; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || !isJSNamedHandler(arg) {
			continue
		}
		name := strings.TrimSpace(arg.Content(src))
		if name != "" {
			handlers = append(handlers, name)
		}
	}
	return handlers
}

// isJSNamedHandler reports whether a JavaScript route argument has a resolvable name.
func isJSNamedHandler(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "member_expression", "subscript_expression":
		return true
	default:
		return false
	}
}
