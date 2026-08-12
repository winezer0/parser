package typescript

import (
	"regexp"

	sitter "github.com/winezer0/parser/tsitter"
)

// routeHandlerFromLine extracts a named handler from a framework route object line.
func routeHandlerFromLine(line string, pattern *regexp.Regexp) string {
	if pattern == nil {
		return ""
	}
	matches := pattern.FindStringSubmatch(line)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

// tsDecoratorHandlerName returns the method name following a TypeScript decorator.
func tsDecoratorHandlerName(decorator *sitter.Node, src []byte) string {
	if decorator == nil {
		return ""
	}
	method := decorator.NextNamedSibling()
	if method == nil || method.Type() != "method_definition" {
		return ""
	}
	name := method.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	return name.Content(src)
}
