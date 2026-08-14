package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitActixEdges Scans Rust source code for Actix-web framework semantics
func (h *RustHandler) emitActixEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	hasActixImport := false
	index := langutils.GetSyntaxNodeIndex(ctx, em.Root)
	for _, nodeType := range []string{"use_declaration", "use_as_clause"} {
		for _, n := range index.Nodes(nodeType) {
			if strings.Contains(n.Content(src), "actix_web") {
				hasActixImport = true
			}
		}
	}
	if !hasActixImport {
		return
	}
	for _, n := range index.Nodes("attribute_item") {
		h.emitActixRouteAttr(n, src, em, funcRanges)
	}
	for _, n := range index.Nodes("call_expression") {
		h.emitActixServerRun(n, src, em, funcRanges)
	}
}

var actixRouteAttrs = map[string]string{
	"get":    "GET",
	"post":   "POST",
	"put":    "PUT",
	"delete": "DELETE",
	"patch":  "PATCH",
}

func (h *RustHandler) emitActixRouteAttr(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *basetypes.FuncRangeIndex) {
	filePath := em.FilePath
	result := em.Result
	text := node.Content(src)
	text = strings.TrimPrefix(text, "#[")
	text = strings.TrimSuffix(text, "]")
	parenIdx := strings.Index(text, "(")
	if parenIdx < 0 {
		return
	}
	attrName := strings.TrimSpace(text[:parenIdx])
	httpMethod, ok := actixRouteAttrs[attrName]
	if !ok {
		return
	}
	inner := text[parenIdx+1:]
	if end := strings.LastIndex(inner, ")"); end >= 0 {
		inner = inner[:end]
	}
	routePath := strings.TrimSpace(strings.Split(inner, ",")[0])
	routePath = strings.Trim(routePath, "\"")
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingRustFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	canonical, paramNames := graphrelations.NormalizeRoutePath(routePath)
	contractID := graphrelations.BuildContractID("http", httpMethod, canonical)
	toNode := basetypes.ToNode{Name: attrName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, line)
	meta := map[string]any{
		basetypes.MetaHTTPMethod: httpMethod,
		basetypes.MetaRoutePath:  canonical,
		basetypes.MetaContractID: contractID,
	}
	edge.Via = basetypes.ViaActixRoute
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	edge.Meta = meta
	result.AddEdge(em.PrepareEdge(edge))
	// Emit route event node
	emitRustRouteEvent(canonical, httpMethod, contractID, callerID, line, basetypes.FrameworkActix, rustRouteHandlerName(result, callerID), em)
}

func (h *RustHandler) emitActixServerRun(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, funcRanges *basetypes.FuncRangeIndex) {
	filePath := em.FilePath
	result := em.Result
	function := node.ChildByFieldName("function")
	if function == nil {
		return
	}
	name := function.Content(src)
	if name != "run" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	callerID := findEnclosingRustFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	toNode := basetypes.ToNode{Name: "HttpServer::run", Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false} //TODO uses hardcoded string
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeSpawns, filePath, line)
	edge.Via = basetypes.ViaActixServer
	result.AddEdge(em.PrepareEdge(edge))
}
