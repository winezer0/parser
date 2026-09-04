package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goGinRouteMethods Gin routing method name
var goGinRouteMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true,
	"PATCH": true, "OPTIONS": true, "HEAD": true, "CONNECT": true,
	"Any": true, "Handle": true, "HandleFunc": true,
}

// goGinEvent Delayed logging of Gin routing events
type goGinEvent struct {
	method      string
	path        string
	line        int
	handlers    []string
	middlewares []string
	framework   string
	router      string
}

// ginDispatchRe matches the Gin middleware chain dispatcher: handlers[i](c) pattern
var ginDispatchRe = regexp.MustCompile(`\bhandlers\s*\[[^\]]+\]\s*\(`)

// ginRegisterRe matches Gin routing/middleware registration verbs
var ginRegisterRe = regexp.MustCompile(`\.(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS|Any|Match|Handle|Use)\s*\(`)

// detectGoGinRoute detects Gin route registration
func detectGoGinRoute(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goGinRouteMethods[method] {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", false
	}
	firstArg := args.NamedChild(0)
	if firstArg == nil {
		return "", false
	}
	if firstArg.Type() != "interpreted_string_literal" && firstArg.Type() != "raw_string_literal" {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"`")
	if path == "" || !strings.HasPrefix(path, "/") {
		return "", false
	}
	return path, true
}

// emitGoGinRoutes emits Gin routing event nodes
// Each HTTP method + path combination generates an independent node, and the node ID uses the standard ToNode encoding format.
// The path is automatically normalized into the form {p1}, {p2}... and is accompanied by contract_id
func (h *GoHandler) emitGoGinRoutes(events []goGinEvent, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		// Path normalization: :id / <int:id> / {id} → {p1}..., retaining original parameter names
		canonical, paramNames := graphrelations.NormalizeRoutePath(e.path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)

		// Use ToNode standardized encoding to construct the node ID, and the Method field carries the HTTP method
		routeToNode := basetypes.ToNode{
			NodeKind:   basetypes.KindEvent,
			Name:       canonical,
			Method:     e.method,
			FilePath:   em.FilePath,
			IsResolved: true,
		}
		routeID := basetypes.ToNodeIDWithContext(routeToNode, em.Context)
		if _, ok := seen[routeID]; !ok {
			seen[routeID] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:             basetypes.EventKindRoute,
				basetypes.MetaPath:                  canonical,
				basetypes.MetaHTTPMethod:            e.method,
				basetypes.MetaFramework:             e.framework,
				basetypes.MetaContractID:            contractID,
				basetypes.MetaRouterOperation:       basetypes.RouterOperationRoute,
				basetypes.MetaRouterSymbol:          e.router,
				basetypes.MetaRouterScopeID:         callerID,
				basetypes.MetaRouterFrameworkProof:  "import_receiver",
				basetypes.MetaRouterRawPath:         e.path,
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
			}
			if len(e.handlers) > 0 {
				meta[basetypes.MetaRouteHandlers] = e.handlers
			}
			if len(e.middlewares) > 0 {
				meta[basetypes.MetaRouteMiddlewares] = e.middlewares
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				StartLine: e.line, EndLine: e.line,
				Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
		edge := &basetypes.Edge{
			From: callerID, To: routeID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaMethod:     e.method,
				basetypes.MetaFramework:  e.framework,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// ginRouteHandlers extracts handler candidates from a Gin route call.
func ginRouteHandlers(callExpr *sitter.Node, src []byte) []string {
	if callExpr == nil {
		return nil
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	content := strings.TrimSpace(args.Content(src))
	if len(content) >= 2 && content[0] == '(' && content[len(content)-1] == ')' {
		content = content[1 : len(content)-1]
	}
	return ginHandlerIdents(content)
}

// goRouteParticipants separates framework-specific handler and middleware positions.
func goRouteParticipants(callExpr *sitter.Node, src []byte, framework string) ([]string, []string) {
	candidates := ginRouteHandlers(callExpr, src)
	if len(candidates) == 0 {
		return nil, nil
	}
	if framework == basetypes.FrameworkEcho {
		return []string{candidates[0]}, append([]string(nil), candidates[1:]...)
	}
	return []string{candidates[len(candidates)-1]}, append([]string(nil), candidates[:len(candidates)-1]...)
}

// mineGinMiddleware scans source code tags Gin middleware chain distributor and route registration
func (h *GoHandler) mineGinMiddleware(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hasDispatch := ginDispatchRe.Match(src)
	hasRegister := ginRegisterRe.Match(src)
	if !hasDispatch && !hasRegister {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	nodeByID := map[string]*basetypes.Node{}
	for _, n := range em.Result.Nodes {
		if n.Kind == basetypes.KindMethod || n.Kind == basetypes.KindFunction {
			nodeByID[n.ID] = n
		}
	}
	if hasDispatch {
		for _, m := range ginDispatchRe.FindAllIndex(src, -1) {
			n := nodeByID[funcRangeIndex.FindEnclosingFunc(langutils.LineAt(src, m[0]))]
			if n == nil {
				continue
			}
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaGinDispatcher] = true
		}
	}
	if hasRegister {
		for _, m := range ginRegisterRe.FindAllIndex(src, -1) {
			args := goBalancedCallArgs(src, m[1]-1)
			names := ginHandlerIdents(args)
			if len(names) == 0 {
				continue
			}
			n := nodeByID[funcRangeIndex.FindEnclosingFunc(langutils.LineAt(src, m[0]))]
			if n == nil {
				continue
			}
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			existing, _ := n.Meta[basetypes.MetaGinHandlers].([]string)
			n.Meta[basetypes.MetaGinHandlers] = ginDedupAppend(existing, names)
		}
	}
}

// goBalancedCallArgs returns the source code between '(' at openParenIdx and the match ')'
func goBalancedCallArgs(src []byte, openParenIdx int) string {
	if openParenIdx < 0 || openParenIdx >= len(src) || src[openParenIdx] != '(' {
		return ""
	}
	depth := 0
	i := openParenIdx
	for i < len(src) {
		switch src[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return string(src[openParenIdx+1 : i])
			}
		case '"', '\'', '`':
			q := src[i]
			i++
			for i < len(src) && src[i] != q {
				if src[i] == '\\' && q != '`' {
					i++
				}
				i++
			}
		}
		i++
	}
	return ""
}

// ginHandlerIdents extracts handler identifiers from registered call parameters
func ginHandlerIdents(args string) []string {
	var out []string
	for _, part := range ginSplitTopLevelCommas(args) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part[0] == '"' || part[0] == '`' || strings.HasPrefix(part, "func") {
			continue
		}
		if i := strings.IndexByte(part, '('); i >= 0 {
			part = part[:i]
		}
		part = strings.TrimSpace(part)
		if part != "" && ginIsQualifiedIdent(part) {
			out = append(out, part)
		}
	}
	return out
}

// ginSplitTopLevelCommas splits the parameter string by top comma
func ginSplitTopLevelCommas(s string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// ginIsIdent determines whether a string is a legal Go identifier
func ginIsIdent(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (i > 0 && b >= '0' && b <= '9') {
			continue
		}
		return false
	}
	return len(s) > 0
}

// ginIsQualifiedIdent determines whether a dotted Go selector contains valid identifiers.
func ginIsQualifiedIdent(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) == 0 {
		return false
	}
	for _, part := range parts {
		if !ginIsIdent(part) {
			return false
		}
	}
	return true
}

// ginDedupAppend removes duplicates and appends string slices
func ginDedupAppend(existing, add []string) []string {
	seen := map[string]bool{}
	for _, s := range existing {
		seen[s] = true
	}
	for _, s := range add {
		if !seen[s] {
			seen[s] = true
			existing = append(existing, s)
		}
	}
	return existing
}
