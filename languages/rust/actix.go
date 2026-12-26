package rust

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitActixEdges Scans Rust source code for Actix-web framework semantics
func (h *RustHandler) emitActixEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.rustFunctionBodies(em, ctx)
	hasActixImport := false
	index := ctx.GetSyntaxFacts(em.Root)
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
		h.emitActixRouteAttr(n, src, em)
	}
	h.emitActixBuilderRoutes(src, em, functionBodies)
	for _, n := range index.Nodes("call_expression") {
		h.emitActixServerRun(n, src, em, ctx)
	}
}

var actixRouteAttrs = map[string]string{
	"get":    "GET",
	"post":   "POST",
	"put":    "PUT",
	"delete": "DELETE",
	"patch":  "PATCH",
}

func (h *RustHandler) emitActixRouteAttr(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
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
	pathLiteral := strings.TrimSpace(strings.Split(inner, ",")[0])
	routePath, err := strconv.Unquote(pathLiteral)
	if err != nil || routePath == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	callerID, handlerName := rustActixAttributeHandler(node, result)
	if callerID == "" {
		return
	}
	canonical, _ := graphrelations.NormalizeRoutePath(routePath)
	contractID := graphrelations.BuildContractID("http", httpMethod, canonical)
	// Emit route event node; handler metadata drives the route Provides edge.
	emitRustRouteEvent(canonical, httpMethod, contractID, callerID, line, basetypes.FrameworkActix, handlerName, em)
}

// rustActixAttributeHandler binds an attribute to its next function sibling.
func rustActixAttributeHandler(attribute *sitter.Node, result *basetypes.ExtractionResult) (string, string) {
	declaration := attribute.NextNamedSibling()
	for declaration != nil && declaration.Type() == "attribute_item" {
		declaration = declaration.NextNamedSibling()
	}
	if declaration == nil || declaration.Type() != "function_item" {
		return "", ""
	}
	line := int(declaration.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(declaration.StartPoint().Column)
	for _, candidate := range result.Nodes {
		if candidate.Kind == basetypes.KindFunction && candidate.StartLine == line && candidate.StartCol == col {
			return candidate.ID, candidate.Name
		}
	}
	return "", ""
}

func (h *RustHandler) emitActixServerRun(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	function := node.ChildByFieldName("function")
	if function == nil || function.Type() != "field_expression" {
		return
	}
	field := function.ChildByFieldName("field")
	value := function.ChildByFieldName("value")
	if field == nil || field.Content(src) != "run" || value == nil || value.Type() != "call_expression" {
		return
	}
	factory := value.ChildByFieldName("function")
	if factory == nil || factory.Content(src) != "HttpServer::new" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	callerID := rustConfigOwner(node, h.rustFunctionBodies(em, ctx), result)
	if callerID == "" {
		return
	}
	toNode := basetypes.ToNode{Name: "HttpServer::run", Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false} //TODO uses hardcoded string
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeSpawns, Line: line, SourceCol: col, SourceNode: node, Vias: []string{basetypes.ViaActixServer}})
	result.AddEdge(edge)
	result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticAsyncExecutionUnproven, Message: "Framework launch requires proven factory and scheduling identity; original inferred relation is retained", NodeID: callerID, FilePath: em.FilePath, Line: line, Column: col})
	result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
}
