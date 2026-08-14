package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKtorEdges scans the Ktor framework semantics in Kotlin source code and emits associated edges
func (h *KtHandler) emitKtorEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	index := langutils.GetSyntaxNodeIndex(ctx, em.Root)
	for _, node := range index.Nodes("call_expression") {
		h.emitKtorRouteCall(node, src, em, funcRanges)
	}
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
func (h *KtHandler) emitKtorRouteCall(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *funcRange) {
	filePath := em.FilePath
	result := em.Result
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
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	routePath := extractKtorRoutePath(args, src)
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindMethod, IsResolved: false}
	meta := map[string]any{
		basetypes.MetaHTTPMethod: httpMethod,
		basetypes.MetaRoutePath:  routePath,
		basetypes.MetaHandler:    methodName,
	}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
	edge.Via = basetypes.ViaKtorRoute
	result.AddEdge(em.PrepareEdge(edge))
	// Emit routing event node
	if routePath != "" {
		emitKotlinRouteEvent(routePath, httpMethod, callerID, line, basetypes.FrameworkKtor, "", em)
	}
}

// extractKtorRoutePath extracts the path from the parameters of the Ktor route call
func extractKtorRoutePath(args *sitter.Node, src []byte) string {
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		if arg.Type() == "string" || arg.Type() == "string_literal" {
			for j := 0; j < int(arg.NamedChildCount()); j++ {
				frag := arg.NamedChild(j)
				if frag != nil {
					text := strings.TrimSpace(frag.Content(src))
					if text != "" {
						return text
					}
				}
			}
			return strings.TrimSpace(arg.Content(src))
		}
	}
	return ""
}
