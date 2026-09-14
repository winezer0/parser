package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/languages/langutils/srcutils"
)

var drfRegisterRe = regexp.MustCompile(`(?m)\b([A-Za-z_]\w*)\.register\s*\(\s*['"]([^'"]+)['"]\s*,\s*([A-Za-z_]\w*)`)
var drfClassRe = regexp.MustCompile(`(?m)^class\s+([A-Za-z_]\w*)\s*\(([^)]*ViewSet[^)]*)\)\s*:`)
var drfMethodRe = regexp.MustCompile(`(?m)^\s*def\s+(list|create|retrieve|update|partial_update|destroy)\s*\(`)

type drfRoute struct {
	pattern string
	view    string
	method  string
	line    int
}

// detectPyDRFRoutes extracts standard ViewSet CRUD routes from router registrations.
func detectPyDRFRoutes(src []byte) []djangoRouteEvent {
	source := string(src)
	if !strings.Contains(source, "rest_framework") {
		return nil
	}
	methodsByClass := drfViewSetMethods(source)
	var events []djangoRouteEvent
	for _, match := range drfRegisterRe.FindAllStringSubmatchIndex(source, -1) {
		if len(match) != 8 {
			continue
		}
		prefix := strings.Trim(textSubmatch(source, match, 2), "/")
		view := textSubmatch(source, match, 3)
		classMethods := methodsByClass[view]
		if len(classMethods) == 0 {
			continue
		}
		line := srcutils.LineAt(src, match[0])
		for _, route := range drfCRUDRoutes(prefix, view, classMethods, line) {
			events = append(events, djangoRouteEvent{pattern: route.pattern, view: route.view, method: route.method, line: route.line})
		}
	}
	return events
}

func drfViewSetMethods(source string) map[string]map[string]bool {
	result := make(map[string]map[string]bool)
	classes := drfClassRe.FindAllStringSubmatchIndex(source, -1)
	for i, class := range classes {
		start, end := class[0], len(source)
		if i+1 < len(classes) {
			end = classes[i+1][0]
		}
		methods := make(map[string]bool)
		for _, method := range drfMethodRe.FindAllStringSubmatch(source[start:end], -1) {
			methods[method[1]] = true
		}
		base := strings.ToLower(textSubmatch(source, class, 2))
		if len(methods) == 0 && strings.Contains(base, "modelviewset") {
			for _, method := range []string{"list", "create", "retrieve", "update", "partial_update", "destroy"} {
				methods[method] = true
			}
		}
		if len(methods) == 0 && strings.Contains(base, "readonlymodelviewset") {
			methods["list"], methods["retrieve"] = true, true
		}
		if len(methods) > 0 {
			result[textSubmatch(source, class, 1)] = methods
		}
	}
	return result
}

func drfCRUDRoutes(prefix, view string, methods map[string]bool, line int) []drfRoute {
	collection := "/" + prefix + "/"
	detail := "/" + prefix + "/{id}/"
	definitions := []struct {
		name, method, path string
	}{
		{"list", "GET", collection}, {"create", "POST", collection},
		{"retrieve", "GET", detail}, {"update", "PUT", detail},
		{"partial_update", "PATCH", detail}, {"destroy", "DELETE", detail},
	}
	var routes []drfRoute
	for _, definition := range definitions {
		if methods[definition.name] {
			routes = append(routes, drfRoute{pattern: definition.path, view: view + "." + definition.name, method: definition.method, line: line})
		}
	}
	return routes
}

func textSubmatch(source string, indexes []int, group int) string {
	start := 2 * group
	if start+1 >= len(indexes) || indexes[start] < 0 || indexes[start+1] < 0 {
		return ""
	}
	return source[indexes[start]:indexes[start+1]]
}
