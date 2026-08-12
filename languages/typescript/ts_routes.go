package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// NestJS HTTP method decorator name -> HTTP method
var nestRouteMethods = map[string]string{
	"Get":     "GET",
	"Post":    "POST",
	"Put":     "PUT",
	"Delete":  "DELETE",
	"Patch":   "PATCH",
	"Options": "OPTIONS",
	"Head":    "HEAD",
	"All":     "ANY",
}

// Express route pattern: app.get('/path', ...) or router.post('/path', ...)
var expressRouteRe = regexp.MustCompile(`\.(get|post|put|delete|patch|options|head|all)\s*\(\s*['"\x60](/[^'"\x60]*)['"\x60](?:\s*,\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*))?`)

// emitExpressRoutes detects Express routes (called by ProcessRoutes)

func (h *TSHandler) emitExpressRoutes(src []byte, em *tsemitter.NodeEmitter) {
	seen := make(map[string]struct{})
	for _, m := range expressRouteRe.FindAllStringSubmatch(string(src), -1) {
		method := strings.ToUpper(m[1])
		if method == "ALL" {
			method = "ANY"
		}
		rawPath := m[2]
		canonical, paramNames := graphrelations.NormalizeRoutePath(rawPath)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "express", Name: method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  basetypes.FrameworkExpress,
			basetypes.MetaContractID: contractID,
		}
		if len(m) > 3 && m[3] != "" {
			meta[basetypes.MetaRouteHandlers] = []string{m[3]}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			Meta: meta,
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// --- NestJS ---

type nestRouteEvent struct {
	method  string
	path    string
	handler string
	line    int
}

func (h *TSHandler) emitNestJSRoutes(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	// collect controller prefixes
	controllerPrefixes := detectNestControllerPrefixes(root, src)

	events := detectNestRouteDecorators(root, src)
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		path := e.path
		// append controller prefix (if any)
		if prefix, ok := controllerPrefixes[e.line]; ok && prefix != "" {
			path = prefix + path
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", e.method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "nestjs", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: e.method,
			basetypes.MetaFramework:  basetypes.FrameworkNestJS,
			basetypes.MetaContractID: contractID,
		}
		if e.handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{e.handler}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: e.line, EndLine: e.line, Meta: meta,
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// detectNestControllerPrefixes scans @Controller('prefix') decorators
func detectNestControllerPrefixes(root *sitter.Node, src []byte) map[int]string {
	prefixes := make(map[int]string)
	walkNodes(root, func(n *sitter.Node) {
		if n.Type() != "decorator" {
			return
		}
		text := n.Content(src)
		if !strings.HasPrefix(text, "@Controller") {
			return
		}
		// find the first class definition after Controller
		sibling := n.NextNamedSibling()
		if sibling == nil || sibling.Type() != "class_declaration" {
			return
		}
		classLine := int(sibling.StartPoint().Row) + 1
		// extract path arguments
		args := decoratorArgs(text, "Controller")
		if args != "" {
			args = strings.Trim(args, `'"\x60`)
			if !strings.HasPrefix(args, "/") {
				args = "/" + args
			}
		}
		// associate the prefix with all decorator line numbers after this class definition
		endLine := int(sibling.EndPoint().Row) + 1
		for i := classLine; i <= endLine+50; i++ {
			prefixes[i] = args
		}
	})
	return prefixes
}

// detectNestRouteDecorators scans @Get('/path'), @Post('/path') and similar decorators
func detectNestRouteDecorators(root *sitter.Node, src []byte) []nestRouteEvent {
	var events []nestRouteEvent
	walkNodes(root, func(n *sitter.Node) {
		if n.Type() != "decorator" {
			return
		}
		text := n.Content(src)
		if !strings.HasPrefix(text, "@") {
			return
		}
		// skip non-route decorators like @Controller, @Module, @Injectable
		paren := strings.IndexByte(text, '(')
		decoratorName := text[1:]
		if paren > 0 {
			decoratorName = text[1:paren]
		}
		httpMethod, ok := nestRouteMethods[decoratorName]
		if !ok {
			return
		}
		args := decoratorArgs(text, decoratorName)
		if args == "" {
			return
		}
		args = strings.Trim(args, `'"\x60`)
		events = append(events, nestRouteEvent{
			method:  httpMethod,
			path:    args,
			handler: tsDecoratorHandlerName(n, src),
			line:    int(n.StartPoint().Row) + 1,
		})
	})
	return events
}

// decoratorArgs extracts the args part from @Name(args)
func decoratorArgs(text, name string) string {
	prefix := "@" + name + "("
	idx := strings.Index(text, prefix)
	if idx < 0 {
		return ""
	}
	start := idx + len(prefix)
	end := strings.LastIndex(text, ")")
	if end <= start {
		return ""
	}
	return text[start:end]
}
