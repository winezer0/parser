package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitAxumEdges Scans Rust source code for Axum framework semantics
func (h *RustHandler) emitAxumEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	hasAxumImport := false
	index := langutils.GetSyntaxNodeIndex(ctx, em.Root)
	for _, nodeType := range []string{"use_declaration", "use_as_clause"} {
		for _, n := range index.Nodes(nodeType) {
			if strings.Contains(n.Content(src), "axum") {
				hasAxumImport = true
			}
		}
	}
	if !hasAxumImport {
		return
	}
	for _, n := range index.Nodes("call_expression") {
		h.emitAxumRouteEdge(n, src, em, funcRanges)
	}
}

// emitAxumRouteEdge Detects `.route("/path", get(handler))` calls
func (h *RustHandler) emitAxumRouteEdge(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *basetypes.FuncRangeIndex) {
	filePath := em.FilePath
	result := em.Result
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
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingRustFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	canonical, paramNames := graphrelations.NormalizeRoutePath(path)
	contractID := graphrelations.BuildContractID("http", "ANY", canonical)
	meta := map[string]any{
		basetypes.MetaRoutePath:  canonical,
		basetypes.MetaContractID: contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	if handler != "" {
		meta[basetypes.MetaHandler] = handler
	}
	toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, line)
	edge.Via = basetypes.ViaAxumRoute
	edge.Meta = meta
	result.AddEdge(em.PrepareEdge(edge))
	// Emit route event node
	emitRustRouteEvent(canonical, "ANY", contractID, callerID, line, basetypes.FrameworkAxum, handler, em)
}

// emitRustRouteEvent Emits a Rust route event KindEvent node
func emitRustRouteEvent(path, method, contractID, callerID string, line int, framework, handler string, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	routeNode := &basetypes.Node{
		Kind:      basetypes.KindEvent,
		Name:      path,
		FilePath:  filePath,
		Language:  basetypes.LanguageRust,
		StartLine: line,
		EndLine:   line,
		Meta: map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       path,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  framework,
			basetypes.MetaContractID: contractID,
		},
	}
	if handler != "" {
		routeNode.Meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
	routeNode = em.PrepareNode(routeNode)
	result.AddNode(routeNode)
	result.AddEdge(em.PrepareEdge(&basetypes.Edge{
		From: callerID, To: routeNode.ID, Kind: basetypes.EdgeEmits,
		SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	}))
}

// extractRustStringArg Extracts a Rust string literal argument
func extractRustStringArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	text = strings.TrimSpace(text)
	if len(text) >= 2 && (text[0] == '"' && text[len(text)-1] == '"') {
		return text[1 : len(text)-1]
	}
	return ""
}

func extractRustHandlerArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "call_expression" {
		fn := node.ChildByFieldName("function")
		if fn != nil {
			return fn.Content(src)
		}
	}
	return node.Content(src)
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
