package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitActixEdges 扫描 Rust 源码中的 Actix-web 框架语义
func (h *RustHandler) emitActixEdges(src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	hasActixImport := false

	walkRustNodes(em.Root, func(n *sitter.Node) bool {
		if n.Type() == "use_declaration" || n.Type() == "use_as_clause" {
			text := n.Content(src)
			if strings.Contains(text, "actix_web") {
				hasActixImport = true
				return false
			}
		}
		return true
	})
	if !hasActixImport {
		return
	}
	walkRustNodes(em.Root, func(n *sitter.Node) bool {
		if n.Type() == "attribute_item" {
			h.emitActixRouteAttr(n, src, filePath, result, funcRanges)
		}
		if n.Type() == "call_expression" {
			h.emitActixServerRun(n, src, filePath, result, funcRanges)
		}
		return true
	})
}

var actixRouteAttrs = map[string]string{
	"get":    "GET",
	"post":   "POST",
	"put":    "PUT",
	"delete": "DELETE",
	"patch":  "PATCH",
}

func (h *RustHandler) emitActixRouteAttr(node *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []rustFuncRange) {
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
	canonical, paramNames := basetypes.NormalizeRoutePath(routePath)
	contractID := basetypes.BuildContractID("http", httpMethod, canonical)
	toNode := basetypes.ToNode{Name: attrName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, line)
	meta := map[string]any{
		basetypes.MetaVia:        "actix.route",
		basetypes.MetaHTTPMethod: httpMethod,
		basetypes.MetaRoutePath:  canonical,
		basetypes.MetaContractID: contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	edge.Meta = meta
	result.AddEdge(edge)
	// 发射路由事件节点
	emitRustRouteEvent(canonical, httpMethod, contractID, callerID, line, "actix", filePath, result)
}

func (h *RustHandler) emitActixServerRun(node *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []rustFuncRange) {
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
	toNode := basetypes.ToNode{Name: "HttpServer::run", Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false} //TODO 使用了硬编码字符串
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeSpawns, filePath, line)
	edge.Meta = map[string]any{basetypes.MetaVia: "actix.server"}
	result.AddEdge(edge)
}
