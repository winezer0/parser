package framework

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/csharp/syntax"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

var aspnetGroupRe = regexp.MustCompile(`(?m)(?:var\s+)?([A-Za-z_]\w*)\s*=\s*([A-Za-z_]\w*)\.MapGroup\s*\(\s*"([^"]+)"`)
var aspnetMinimalRouteRe = regexp.MustCompile(`(?m)([A-Za-z_]\w*)\.Map(Get|Post|Put|Delete|Patch)\s*\(\s*"([^"]+)"\s*,\s*([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)?`)
var aspnetMapMethodsRe = regexp.MustCompile(`(?m)([A-Za-z_]\w*)\.MapMethods\s*\(\s*"([^"]+)"\s*,\s*new\s*\[\]\s*\{([^}]+)\}\s*,\s*([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)?`)
var aspnetMethodStringRe = regexp.MustCompile(`"([A-Za-z]+)"`)
var aspnetEndpointFilterRe = regexp.MustCompile(`AddEndpointFilter(?:<([^>]+)>|\(\s*([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*))`)

// EmitMinimalRoutes extracts Minimal API registrations and scoped MapGroup prefixes.
func (h *Handler) EmitMinimalRoutes(src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, ".Map") {
		return
	}
	emitAspNetMinimalGroupFacts(text, em)
	for _, match := range aspnetMinimalRouteRe.FindAllStringSubmatchIndex(text, -1) {
		receiver, method := text[match[2]:match[3]], strings.ToUpper(text[match[4]:match[5]])
		path := text[match[6]:match[7]]
		line := lineAtCSharpOffset(text, match[0])
		handler := h.aspnetMinimalHandler(text, match, 4, em)
		emitAspNetMinimalRoute(minimalRoute{router: receiver, method: method, path: path, handler: handler, filters: aspnetEndpointFilters(text, match[0]), line: line}, em)
	}
	for _, match := range aspnetMapMethodsRe.FindAllStringSubmatchIndex(text, -1) {
		receiver := text[match[2]:match[3]]
		path := text[match[4]:match[5]]
		line := lineAtCSharpOffset(text, match[0])
		handler := h.aspnetMinimalHandler(text, match, 4, em)
		methodsText := text[match[6]:match[7]]
		for _, methodMatch := range aspnetMethodStringRe.FindAllStringSubmatch(methodsText, -1) {
			emitAspNetMinimalRoute(minimalRoute{router: receiver, method: strings.ToUpper(methodMatch[1]), path: path, handler: handler, filters: aspnetEndpointFilters(text, match[0]), line: line}, em)
		}
	}
}

type minimalRoute struct {
	router, method, path, handler string
	filters                       []string
	line                          int
}

// emitAspNetMinimalRoute materializes one Minimal API route event.
func emitAspNetMinimalRoute(route minimalRoute, em *tsemitter.NodeEmitter) {
	router, method, path, handler := route.router, route.method, route.path, route.handler
	filters, line := route.filters, route.line
	canonical, params := graphrelations.NormalizeRoutePath(path)
	contractID := graphrelations.BuildContractID("http", method, canonical)
	meta := map[string]any{
		basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: canonical,
		basetypes.MetaHTTPMethod: method, basetypes.MetaFramework: basetypes.FrameworkASPNet,
		basetypes.MetaContractID: contractID, basetypes.MetaRouterOperation: basetypes.RouterOperationRoute,
		basetypes.MetaRouterSymbol: router, basetypes.MetaRouterScopeID: em.FileID,
		basetypes.MetaRouterRawPath: path, basetypes.MetaRouterFrameworkProof: "map_endpoint_api",
		basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
	}
	if handler != "" {
		meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
	if len(filters) > 0 {
		meta[basetypes.MetaRouteMiddlewares] = filters
	}
	if len(params) > 0 {
		meta[basetypes.MetaPathParams] = params
	}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEvent, Name: canonical, StartLine: line, EndLine: line, Language: basetypes.LanguageCSharp, Meta: meta})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line, Origin: basetypes.OriginASTInferred}))
}

// aspnetMinimalHandler reuses AST-owned closures rather than inventing line-only declarations.
func (h *Handler) aspnetMinimalHandler(source string, match []int, group int, em *tsemitter.NodeEmitter) string {
	offset := match[1]
	if match[group*2] >= 0 {
		offset = match[group*2]
	}
	if handler := h.aspnetClosureAt(uint32(offset), em); handler != "" {
		return handler
	}
	if handler := optionalRegexpGroup(source, match, group); handler != "" {
		return handler
	}
	return ""
}

// aspnetClosureAt requires the registration argument to start at an existing concrete closure.
func (h *Handler) aspnetClosureAt(offset uint32, em *tsemitter.NodeEmitter) string {
	if h.OwnerAt == nil {
		return ""
	}
	handler := ""
	syntax.Walk(em.Root, func(node *tsitter.Node) bool {
		if offset < node.StartByte() || offset >= node.EndByte() {
			return false
		}
		if node.StartByte() != offset {
			return true
		}
		owner := em.Result.NodeByID(h.OwnerAt(node))
		if owner != nil && owner.Kind == basetypes.KindClosure && owner.StartLine == basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row) && owner.StartCol == basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column) {
			handler = owner.ID
			return false
		}
		return true
	})
	return handler
}

// aspnetEndpointFilters extracts endpoint filter candidates from one registration statement.
func aspnetEndpointFilters(source string, offset int) []string {
	statement := source[offset:]
	if end := strings.IndexByte(statement, '\n'); end >= 0 {
		statement = statement[:end]
	}
	var filters []string
	for _, match := range aspnetEndpointFilterRe.FindAllStringSubmatch(statement, -1) {
		if match[1] != "" {
			filters = append(filters, match[1])
		} else if match[2] != "" {
			filters = append(filters, match[2])
		}
	}
	return filters
}

// emitAspNetMinimalGroupFacts emits scoped MapGroup composition without evaluating final route paths.
func emitAspNetMinimalGroupFacts(source string, em *tsemitter.NodeEmitter) {
	for _, match := range aspnetGroupRe.FindAllStringSubmatchIndex(source, -1) {
		child, parent, prefix := source[match[2]:match[3]], source[match[4]:match[5]], source[match[6]:match[7]]
		line := lineAtCSharpOffset(source, match[0])
		fact := basetypes.RouterFact{
			Framework: basetypes.FrameworkASPNet, FrameworkProof: "map_group_api",
			RouterSymbol: child, ParentRouter: parent, ScopeID: em.FileID,
			Operation: basetypes.RouterOperationGroup, RawPath: prefix, NormalizedPath: prefix,
			Line: line, Origin: basetypes.OriginASTResolved, ResolutionState: basetypes.RouterResolutionResolved,
		}
		name := fact.Operation + ":" + parent + ":" + child + ":" + prefix
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEvent, Name: name, StartLine: line, EndLine: line, Language: basetypes.LanguageCSharp, Meta: fact.Meta()})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeEmits, Line: line, Origin: basetypes.OriginASTInferred}))
	}
}

// optionalRegexpGroup safely returns an optional regular-expression group.
func optionalRegexpGroup(source string, match []int, group int) string {
	index := group * 2
	if index+1 >= len(match) || match[index] < 0 {
		return ""
	}
	return source[match[index]:match[index+1]]
}

// lineAtCSharpOffset converts a byte offset to a one-based line number.
func lineAtCSharpOffset(source string, offset int) int {
	return strings.Count(source[:offset], "\n") + 1
}
