package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitAxumEdges Scans Rust source code for Axum framework semantics
func (h *RustHandler) emitAxumEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	functionBodies := h.rustFunctionBodies(em, ctx)
	hasAxumImport := false
	for _, binding := range result.ImportBindingFacts {
		if binding.RawImportPath == "axum" || strings.HasPrefix(binding.RawImportPath, "axum::") {
			hasAxumImport = true
			break
		}
	}
	index := ctx.GetSyntaxFacts(em.Root)
	if !hasAxumImport {
		return
	}
	for _, n := range index.Nodes("call_expression") {
		h.emitAxumRouteEdge(n, src, em, funcRanges, functionBodies)
	}
}

// emitAxumRouteEdge Detects `.route("/path", get(handler))` calls
func (h *RustHandler) emitAxumRouteEdge(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *basetypes.FuncRangeIndex, functionBodies *functions.FunctionBodyIndex) {
	methodName := ""
	if function := node.ChildByFieldName("function"); function != nil {
		methodName = function.Content(src)
		if strings.HasSuffix(methodName, ".route") || strings.HasSuffix(methodName, ".route_with") {
			methodName = methodName[strings.LastIndex(methodName, ".")+1:]
		}
	}
	if methodName != "route" && methodName != "route_with" {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return
	}
	path := extractRustStringArg(args.NamedChild(0), src)
	if path == "" {
		return
	}
	handler := extractRustHandlerArg(args.NamedChild(1), src)
	httpMethod := rustAxumRoutingMethod(args.NamedChild(1), src)
	line := int(node.StartPoint().Row) + 1
	callerID := rustOwnerAt(functionBodies, funcRanges, line, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column))
	if callerID == "" {
		return
	}
	canonical, _ := graphrelations.NormalizeRoutePath(path)
	contractID := graphrelations.BuildContractID("http", httpMethod, canonical)
	// Emit route event node; handler metadata drives the route Provides edge.
	route := emitRustRouteEvent(canonical, httpMethod, contractID, callerID, line, basetypes.FrameworkAxum, handler, em)
	applyAxumLayers(route, node, src)
}

// rustAxumRoutingMethod confirms a static Axum routing wrapper.
func rustAxumRoutingMethod(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "call_expression" {
		return "ANY"
	}
	function := node.ChildByFieldName("function")
	if function == nil {
		return "ANY"
	}
	name := function.Content(src)
	if !strings.HasPrefix(name, "axum::routing::") {
		return "ANY"
	}
	switch strings.TrimPrefix(name, "axum::routing::") {
	case "get":
		return "GET"
	case "post":
		return "POST"
	case "put":
		return "PUT"
	case "delete":
		return "DELETE"
	case "patch":
		return "PATCH"
	case "head":
		return "HEAD"
	case "options":
		return "OPTIONS"
	}
	return "ANY"
}

// emitRustRouteEvent Emits a Rust route event KindEvent node
func emitRustRouteEvent(path, method, contractID, callerID string, line int, framework, handler string, em *tsemitter.NodeEmitter) *basetypes.Node {
	filePath := em.FilePath
	result := em.Result
	routeSpec := tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindEvent, Name: path, FilePath: filePath,
		Language: basetypes.LanguageRust, StartLine: line, EndLine: line,
		Meta: map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       path,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  framework,
			basetypes.MetaContractID: contractID,
		},
	}
	if handler != "" {
		routeSpec.Meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
	routeNode := em.Node(routeSpec)
	result.AddNode(routeNode)
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: basetypes.ToNode{ID: routeNode.ID, IsResolved: true},
		Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	}))
	return routeNode
}

// extractRustStringArg Extracts a Rust string literal argument
func extractRustStringArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	text = strings.TrimSpace(text)
	if node.Type() == "string_literal" && len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		return text[1 : len(text)-1]
	}
	if node.Type() == "raw_string_literal" && strings.HasPrefix(text, "r") {
		quote := strings.IndexByte(text, '"')
		if quote < 1 || strings.Trim(text[1:quote], "#") != "" {
			return ""
		}
		suffix := "\"" + strings.Repeat("#", quote-1)
		if strings.HasSuffix(text, suffix) && len(text) > quote+len(suffix) {
			return text[quote+1 : len(text)-len(suffix)]
		}
	}
	return ""
}

func extractRustHandlerArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "call_expression" {
		args := node.ChildByFieldName("arguments")
		if args != nil && args.NamedChildCount() > 0 {
			return extractRustHandlerArg(args.NamedChild(int(args.NamedChildCount())-1), src)
		}
	}
	return strings.TrimSpace(node.Content(src))
}

// walkRustNodes Walks all child nodes of the AST
func walkRustNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkRustNodes(node.NamedChild(i), visit)
	}
}
