package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var gorillaConstructorRe = regexp.MustCompile(`(?m)\b([A-Za-z_]\w*)\s*:?=\s*([A-Za-z_]\w*)\.NewRouter\s*\(`)
var gorillaSubrouterRe = regexp.MustCompile("(?m)\\b([A-Za-z_]\\w*)\\s*:?=\\s*([A-Za-z_]\\w*)\\.PathPrefix\\s*\\(\\s*[\\\"`]([^\\\"`]+)[\\\"`]\\s*\\)\\.Subrouter\\s*\\(")
var gorillaRouteCallRe = regexp.MustCompile(`\b([A-Za-z_]\w*)\.(HandleFunc|Handle)\s*\(`)
var gorillaMethodsRe = regexp.MustCompile("^\\s*\\.Methods\\s*\\(([^)]*)\\)")
var gorillaStringRe = regexp.MustCompile("^[\\\"`](.*)[\\\"`]$")
var gorillaMethodRe = regexp.MustCompile(`["']([A-Za-z]+)["']`)

// emitGoGorillaRoutes extracts Gorilla mux registrations and method chains.
// The parser-level implementation is intentionally file-local; project-level
// cross-file resolution is delegated to the indexer enrichment stage.
func (h *GoHandler) emitGoGorillaRoutes(src []byte, imports map[string]string, bodies *functions.FunctionBodyIndex, em *tsemitter.NodeEmitter) {
	if !hasGorillaMuxImport(imports) {
		return
	}
	text := string(src)
	routers := gorillaRouterSymbols(text, imports)
	prefixes := gorillaSubrouterPrefixes(text, routers)
	var events []goGinEvent
	for _, match := range gorillaRouteCallRe.FindAllStringIndex(text, -1) {
		callStart := match[0]
		receiverMatch := gorillaRouteCallRe.FindStringSubmatch(text[match[0]:match[1]])
		if len(receiverMatch) != 3 || !routers[receiverMatch[1]] {
			continue
		}
		open := strings.Index(text[callStart:match[1]], "(") + callStart
		args := goBalancedCallArgs(src, open)
		parts := ginSplitTopLevelCommas(args)
		if len(parts) < 2 {
			continue
		}
		path := parseGorillaString(parts[0])
		if path == "" || !strings.HasPrefix(path, "/") {
			continue
		}
		handlers := ginHandlerIdents(strings.Join(parts[1:], ","))
		end := open + len(args) + 2
		methods := gorillaChainedMethods(text[end:])
		if len(methods) == 0 {
			methods = []string{"ANY"}
		}
		path = joinGoRouterPrefix(prefixes[receiverMatch[1]], path)
		line := srcutils.LineAt(src, callStart)
		for _, method := range methods {
			events = append(events, goGinEvent{col: basetypes.SourceColumnFromTreeSitterColumn(uint32(srcutils.ColumnAt(src, callStart))), method: method, path: path, line: line, offset: uint32(callStart), handlers: handlers, framework: basetypes.FrameworkGorillaMux, router: receiverMatch[1]})
		}
	}
	h.emitGoGinRoutes(events, func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
}

func hasGorillaMuxImport(imports map[string]string) bool {
	for _, path := range imports {
		if goImportPathMatches(path, "github.com/gorilla/mux") {
			return true
		}
	}
	return false
}

// isGoGorillaRouteCall identifies a route registration that should not become a business call edge.
func isGoGorillaRouteCall(receiver, method string, src []byte, imports map[string]string) bool {
	if !hasGorillaMuxImport(imports) || (method != "Handle" && method != "HandleFunc") {
		return false
	}
	return gorillaRouterSymbols(string(src), imports)[receiver]
}

func gorillaRouterSymbols(source string, imports map[string]string) map[string]bool {
	routers := make(map[string]bool)
	for _, match := range gorillaConstructorRe.FindAllStringSubmatch(source, -1) {
		routers[match[1]] = true
	}
	for alias, path := range imports {
		if !goImportPathMatches(path, "github.com/gorilla/mux") {
			continue
		}
		typed := regexp.MustCompile(`(?m)\b([A-Za-z_]\w*)\s+\*?` + regexp.QuoteMeta(alias) + `\.Router\b`)
		for _, match := range typed.FindAllStringSubmatch(source, -1) {
			routers[match[1]] = true
		}
	}
	changed := true
	for changed {
		changed = false
		for _, match := range gorillaSubrouterRe.FindAllStringSubmatch(source, -1) {
			if routers[match[2]] && !routers[match[1]] {
				routers[match[1]] = true
				changed = true
			}
		}
	}
	return routers
}

func gorillaSubrouterPrefixes(source string, routers map[string]bool) map[string]string {
	prefixes := make(map[string]string)
	for _, match := range gorillaSubrouterRe.FindAllStringSubmatch(source, -1) {
		if routers[match[2]] {
			prefixes[match[1]] = joinGoRouterPrefix(prefixes[match[2]], match[3])
		}
	}
	return prefixes
}

func gorillaChainedMethods(source string) []string {
	match := gorillaMethodsRe.FindStringSubmatch(source)
	if len(match) != 2 {
		return nil
	}
	var methods []string
	for _, method := range gorillaMethodRe.FindAllStringSubmatch(match[1], -1) {
		methods = append(methods, strings.ToUpper(method[1]))
	}
	return methods
}

func parseGorillaString(value string) string {
	value = strings.TrimSpace(value)
	match := gorillaStringRe.FindStringSubmatch(value)
	if len(match) != 2 {
		return ""
	}
	return match[1]
}
