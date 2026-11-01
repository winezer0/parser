package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKtorEdges scans the Ktor framework semantics in Kotlin source code and emits associated edges
func (h *KtHandler) emitKtorEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if !hasKtorRoutingImport(em.Root, src) {
		return
	}
	functionBodies := h.kotlinFunctionBodies(em, ctx)
	walkKtorNodes(em.Root, func(node *sitter.Node) bool {
		h.emitKtorRouteCall(node, src, em, functionBodies)
		return true
	})
}

func hasKtorRoutingImport(root *sitter.Node, src []byte) bool {
	found := false
	walkKtorNodes(root, func(node *sitter.Node) bool {
		if node.Type() == "import_header" && strings.Contains(node.Content(src), "io.ktor") {
			found = true
			return false
		}
		return true
	})
	return found
}

// walkKtorNodes traverses all child nodes of the AST (including unnamed nodes to override the Kotlin function_body)
func walkKtorNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		walkKtorNodes(node.Child(i), visit)
	}
}

// ktorHTTPMethods is a list of HTTP method names supported by Ktor
var ktorHTTPMethods = map[string]string{
	"get":     "GET",
	"post":    "POST",
	"put":     "PUT",
	"delete":  "DELETE",
	"patch":   "PATCH",
	"head":    "HEAD",
	"options": "OPTIONS",
}

// emitKtorRouteCall detects Ktor route calls and emits edges
func (h *KtHandler) emitKtorRouteCall(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, functionBodies *functions.FunctionBodyIndex) {
	if node == nil {
		return
	}
	methodName := ""
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "simple_identifier" && methodName == "" {
			methodName = c.Content(src)
		}
	}
	if methodName == "" {
		return
	}
	httpMethod, isRoute := ktorHTTPMethods[methodName]
	if !isRoute {
		return
	}
	args := ktorCallArguments(node)
	if args == nil {
		return
	}
	routePath, hasRoutePath := extractKtorRoutePath(args, src)
	handler := extractKtorRouteHandler(args, src)
	line := int(node.StartPoint().Row) + 1
	callerID := functionBodies.FindEnclosingFuncAtByte(node.StartByte())
	if callerID == "" {
		return
	}
	// Emit a routing event. Inline Ktor DSL lambdas have no stable handler node;
	// explicit function references are retained in route metadata for Provides derivation.
	if hasRoutePath {
		route := emitKotlinRouteEvent(routePath, httpMethod, callerID, line, basetypes.FrameworkKtor, handler, em)
		applyKtorInstallations(route, node, src, em.Root)
	}
}

func isKtorHTTPMethod(name string) bool {
	_, ok := ktorHTTPMethods[name]
	return ok
}

func ktorCallArguments(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if args := node.ChildByFieldName("arguments"); args != nil {
		return args
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "call_suffix" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			args := child.NamedChild(j)
			if args != nil && args.Type() == "value_arguments" {
				return args
			}
		}
	}
	return nil
}

// extractKtorRoutePath extracts the path from the parameters of the Ktor route call.
// An empty string is a valid Ktor root route and is returned with hasPath=true.
func extractKtorRoutePath(args *sitter.Node, src []byte) (path string, hasPath bool) {
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := unwrapKtorValueArgument(args.NamedChild(i))
		if arg == nil {
			continue
		}
		if arg.Type() == "string" || arg.Type() == "string_literal" {
			var literal strings.Builder
			for j := 0; j < int(arg.NamedChildCount()); j++ {
				frag := arg.NamedChild(j)
				if frag == nil || frag.Type() != "string_content" {
					return "", false
				}
				literal.WriteString(frag.Content(src))
			}
			if arg.NamedChildCount() > 0 {
				return literal.String(), true
			}
			rawPath := strings.TrimSpace(arg.Content(src))
			if len(rawPath) >= 2 && rawPath[0] == '"' && rawPath[len(rawPath)-1] == '"' {
				return rawPath[1 : len(rawPath)-1], true
			}
			return strings.Trim(rawPath, " \t\"'`"), true
		}
	}
	return "", false
}

// extractKtorRouteHandler extracts an explicit function reference from route arguments.
// The usual `get("/path") { ... }` DSL form is intentionally handlerless because its
// inline lambda does not have a stable callable node at this stage.
func extractKtorRouteHandler(args *sitter.Node, src []byte) string {
	if args == nil {
		return ""
	}
	foundPath := false
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := unwrapKtorValueArgument(args.NamedChild(i))
		if arg == nil {
			continue
		}
		if !foundPath {
			if arg.Type() == "string" || arg.Type() == "string_literal" {
				foundPath = true
			}
			continue
		}
		switch arg.Type() {
		case "simple_identifier", "identifier":
			return strings.TrimSpace(arg.Content(src))
		case "callable_reference":
			return strings.TrimPrefix(strings.TrimSpace(arg.Content(src)), "::")
		}
	}
	return ""
}

func unwrapKtorValueArgument(node *sitter.Node) *sitter.Node {
	for node != nil && node.Type() == "value_argument" && node.NamedChildCount() > 0 {
		node = node.NamedChild(0)
	}
	return node
}
