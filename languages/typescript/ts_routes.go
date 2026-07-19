package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// NestJS HTTP 方法装饰器名 → HTTP method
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
var expressRouteRe = regexp.MustCompile(`\.(get|post|put|delete|patch|options|head|all)\s*\(\s*['"\x60](/[^'"\x60]*)['"\x60]`)

// emitExpressRoutes 检测 Express 路由（由 ProcessRoutes 调用）

func (h *TSHandler) emitExpressRoutes(src []byte, em *basetypes.NodeEmitter) {
	seen := make(map[string]struct{})
	for _, m := range expressRouteRe.FindAllStringSubmatch(string(src), -1) {
		method := strings.ToUpper(m[1])
		if method == "ALL" {
			method = "ANY"
		}
		rawPath := m[2]
		canonical, paramNames := basetypes.NormalizeRoutePath(rawPath)
		contractID := basetypes.BuildContractID("http", method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "express", Name: method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  "route",
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  "express",
			basetypes.MetaContractID: contractID,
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
	method string
	path   string
	line   int
}

func (h *TSHandler) emitNestJSRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	// 收集 controller 前缀
	controllerPrefixes := detectNestControllerPrefixes(root, src)

	events := detectNestRouteDecorators(root, src)
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		path := e.path
		// 拼接 controller 前缀（如果有）
		if prefix, ok := controllerPrefixes[e.line]; ok && prefix != "" {
			path = prefix + path
		}
		canonical, paramNames := basetypes.NormalizeRoutePath(path)
		contractID := basetypes.BuildContractID("http", e.method, canonical)

		routeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: "nestjs", Name: e.method + ":" + canonical, IsResolved: true}, em.Context)
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:  "route",
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: e.method,
			basetypes.MetaFramework:  "nestjs",
			basetypes.MetaContractID: contractID,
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

// detectNestControllerPrefixes 扫描 @Controller('prefix') 装饰器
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
		// 查找 Controller 后第一个类定义
		sibling := n.NextNamedSibling()
		if sibling == nil || sibling.Type() != "class_declaration" {
			return
		}
		classLine := int(sibling.StartPoint().Row) + 1
		// 提取路径参数
		args := decoratorArgs(text, "Controller")
		if args != "" {
			args = strings.Trim(args, `'"\x60`)
			if !strings.HasPrefix(args, "/") {
				args = "/" + args
			}
		}
		// 将 prefix 关联到该类定义之后的所有装饰器行号
		endLine := int(sibling.EndPoint().Row) + 1
		for i := classLine; i <= endLine+50; i++ {
			prefixes[i] = args
		}
	})
	return prefixes
}

// detectNestRouteDecorators 扫描 @Get('/path'), @Post('/path') 等装饰器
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
		// 跳过 @Controller, @Module, @Injectable 等非路由装饰器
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
			method: httpMethod,
			path:   args,
			line:   int(n.StartPoint().Row) + 1,
		})
	})
	return events
}

// decoratorArgs 提取 @Name(args) 中的 args 部分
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
