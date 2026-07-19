package langutils

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
)

var (
	templateScriptStyleRe = regexp.MustCompile(`(?is)<(script|style)\b[^>]*>.*?</(?:script|style)>`)
	templateTagRe         = regexp.MustCompile(`<([A-Za-z][\w.-]*(?::[\w.-]+)?)`)
)

var templateBuiltins = map[string]bool{
	"Teleport": true, "Suspense": true, "KeepAlive": true, "Transition": true,
	"TransitionGroup": true, "Component": true, "Slot": true, "Template": true,
	"Fragment": true, "Code": true, "Debug": true, "Comment": true,
}

func MineTemplateComponentUsages(src []byte, filePath, componentID string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	tmpl := templateScriptStyleRe.ReplaceAllFunc(src, blankPreservingNewlines)
	for _, idx := range templateTagRe.FindAllSubmatchIndex(tmpl, -1) {
		raw := string(tmpl[idx[2]:idx[3]])
		if !isComponentTagName(raw) {
			continue
		}
		name := ComponentRefName(raw)
		if name == "" || templateBuiltins[name] {
			continue
		}
		line := 1 + strings.Count(string(tmpl[:idx[0]]), "\n")
		edge := &basetypes.Edge{
			From: componentID, To: basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}, pc),
			Kind: basetypes.EdgeReferences, SourceFile: filePath,
			Line: line, Origin: basetypes.OriginASTResolved,
			Meta: map[string]any{basetypes.MetaTemplate: true},
		}
		result.AddEdge(edge)
	}
}

func isComponentTagName(raw string) bool {
	if raw == "" || strings.HasPrefix(raw, "svelte:") || strings.HasPrefix(raw, "astro:") {
		return false
	}
	if unicode.IsUpper(rune(raw[0])) {
		return true
	}
	return strings.Contains(raw, "-")
}

func ComponentRefName(raw string) string {
	if raw == "" {
		return ""
	}
	if unicode.IsUpper(rune(raw[0])) {
		return raw
	}
	var b strings.Builder
	for _, p := range strings.Split(raw, "-") {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}
