package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	sitter "github.com/winezer0/parser/tsitter"
)

// detectGoFrameworkRoute identifies a route only when imports and receiver construction prove the framework.
func detectGoFrameworkRoute(callExpr *sitter.Node, receiver, method string, src []byte, imports map[string]string) (string, string, string, bool) {
	framework := goRouteFramework(receiver, imports, goRouterScopeSource(callExpr, src), 0)
	if framework == "" || !goFrameworkRouteMethod(framework, method) {
		return "", "", "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", "", "", false
	}
	pathIndex := 0
	if (framework == basetypes.FrameworkGin && method == "Handle") || (framework == basetypes.FrameworkChi && method == "Method") {
		pathIndex = 1
	}
	if int(args.NamedChildCount()) <= pathIndex {
		return "", "", "", false
	}
	pathNode := args.NamedChild(pathIndex)
	if pathNode == nil || (pathNode.Type() != "interpreted_string_literal" && pathNode.Type() != "raw_string_literal") {
		return "", "", "", false
	}
	path := strings.Trim(pathNode.Content(src), "\"`")
	httpMethod := strings.ToUpper(method)
	if framework == basetypes.FrameworkNetHTTP {
		httpMethod = "ANY"
		if fields := strings.Fields(path); len(fields) == 2 && strings.HasPrefix(fields[1], "/") {
			httpMethod, path = strings.ToUpper(fields[0]), fields[1]
		}
	}
	if method == "Any" || method == "All" {
		httpMethod = "ANY"
	}
	return path, httpMethod, framework, strings.HasPrefix(path, "/")
}

// goRouterScopeSource returns the enclosing function or method source used for local router evidence.
func goRouterScopeSource(node *sitter.Node, src []byte) []byte {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "function_declaration" || current.Type() == "method_declaration" || current.Type() == "func_literal" {
			return []byte(current.Content(src))
		}
	}
	return src
}

// goRouteReceiverPrefix resolves a bounded same-file Group prefix chain.
func goRouteReceiverPrefix(receiver string, src []byte, depth int) string {
	if depth > 4 || receiver == "" {
		return ""
	}
	pattern := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(receiver) + `\s*:?=\s*([A-Za-z_]\w*)\.Group\s*\(\s*["` + "`" + `]([^"` + "`" + `]+)["` + "`" + `]`)
	match := pattern.FindSubmatch(src)
	if len(match) != 3 {
		return ""
	}
	return joinGoRouterPrefix(goRouteReceiverPrefix(string(match[1]), src, depth+1), string(match[2]))
}

// joinGoRouterPrefix joins two normalized router path fragments.
func joinGoRouterPrefix(prefix, path string) string {
	if prefix == "" {
		return path
	}
	return strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
}

// goFrameworkRouteMethod reports whether a method registers a route for the framework.
func goFrameworkRouteMethod(framework, method string) bool {
	switch framework {
	case basetypes.FrameworkGin, basetypes.FrameworkEcho:
		return goGinRouteMethods[method]
	case basetypes.FrameworkChi:
		return map[string]bool{"Get": true, "Post": true, "Put": true, "Delete": true, "Patch": true, "Options": true, "Head": true, "Method": true, "Handle": true, "HandleFunc": true}[method]
	case basetypes.FrameworkFiber:
		return map[string]bool{"Get": true, "Post": true, "Put": true, "Delete": true, "Patch": true, "Options": true, "Head": true, "All": true}[method]
	case basetypes.FrameworkNetHTTP:
		return method == "Handle" || method == "HandleFunc"
	}
	return false
}

// goRouteFramework resolves a receiver framework from imports, types, and bounded parent chains.
func goRouteFramework(receiver string, imports map[string]string, src []byte, depth int) string {
	if depth > 4 || receiver == "" {
		return ""
	}
	if framework := goFrameworkForImport(imports[receiver]); framework == basetypes.FrameworkNetHTTP {
		return framework
	}
	for alias, importPath := range imports {
		framework := goFrameworkForImport(importPath)
		if framework == "" || framework == basetypes.FrameworkNetHTTP {
			continue
		}
		for _, candidateAlias := range goFrameworkImportAliases(alias, framework) {
			quotedReceiver, quotedAlias := regexp.QuoteMeta(receiver), regexp.QuoteMeta(candidateAlias)
			constructor := regexp.MustCompile(`(?m)\b` + quotedReceiver + `\s*:?=\s*` + quotedAlias + `\.(?:Default|New|NewRouter)\s*\(`)
			typed := regexp.MustCompile(`\b` + quotedReceiver + `\s+\*?` + quotedAlias + `\.(?:Engine|Router|Echo|App|Mux|Route)\b`)
			if constructor.Match(src) || typed.Match(src) {
				return framework
			}
		}
	}
	parent := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(receiver) + `\s*:?=\s*([A-Za-z_]\w*)\.(?:Group|Route|With)\s*\(`).FindSubmatch(src)
	if len(parent) == 2 {
		return goRouteFramework(string(parent[1]), imports, src, depth+1)
	}
	return ""
}

// goFrameworkImportAliases returns configured and canonical package aliases.
func goFrameworkImportAliases(discovered, framework string) []string {
	canonical := map[string]string{basetypes.FrameworkGin: "gin", basetypes.FrameworkEcho: "echo", basetypes.FrameworkChi: "chi", basetypes.FrameworkFiber: "fiber", basetypes.FrameworkGorillaMux: "mux"}[framework]
	if canonical == "" || canonical == discovered {
		return []string{discovered}
	}
	return []string{discovered, canonical}
}

// goFrameworkForImport maps a Go import path to a supported routing framework.
func goFrameworkForImport(importPath string) string {
	switch {
	case goImportPathMatches(importPath, "github.com/gin-gonic/gin"):
		return basetypes.FrameworkGin
	case goImportPathMatches(importPath, "github.com/labstack/echo"):
		return basetypes.FrameworkEcho
	case goImportPathMatches(importPath, "github.com/go-chi/chi"):
		return basetypes.FrameworkChi
	case goImportPathMatches(importPath, "github.com/gofiber/fiber"):
		return basetypes.FrameworkFiber
	case goImportPathMatches(importPath, "github.com/gorilla/mux"):
		return basetypes.FrameworkGorillaMux
	case hasNetHTTPServeMuxAPI(importPath):
		return basetypes.FrameworkNetHTTP
	}
	return ""
}

// hasNetHTTPServeMuxAPI proves the standard-library routing package through its API directory.
func hasNetHTTPServeMuxAPI(importPath string) bool {
	_, ok := stdlib.LookupFunction(basetypes.LanguageGo, importPath, "NewServeMux")
	return ok
}

// goImportPathMatches accepts an exact module path or its numeric major-version suffix.
func goImportPathMatches(importPath, base string) bool {
	if importPath == base {
		return true
	}
	suffix := strings.TrimPrefix(importPath, base+"/v")
	if suffix == importPath || suffix == "" {
		return false
	}
	for _, char := range suffix {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
