package langutils

import (
	"regexp"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

var (
	expoNameRe     = regexp.MustCompile(`\bName\s*\(\s*"([^"]+)"`)
	expoFunctionRe = regexp.MustCompile(`\b(Async)?Function\s*\(\s*"([^"]+)"`)
)

type ExpoExport struct {
	Module string
	Method string
	Async  bool
	Offset int
}

func ExtractExpoModules(src []byte) []ExpoExport {
	s := string(src)
	if !strings.Contains(s, "ModuleDefinition") {
		return nil
	}
	type marker struct {
		off    int
		isName bool
		name   string
		async  bool
	}
	var markers []marker
	for _, m := range expoNameRe.FindAllStringSubmatchIndex(s, -1) {
		markers = append(markers, marker{off: m[0], isName: true, name: s[m[2]:m[3]]})
	}
	for _, m := range expoFunctionRe.FindAllStringSubmatchIndex(s, -1) {
		markers = append(markers, marker{off: m[0], name: s[m[4]:m[5]], async: m[2] >= 0})
	}
	sort.Slice(markers, func(i, j int) bool { return markers[i].off < markers[j].off })

	curModule := ""
	var out []ExpoExport
	for _, mk := range markers {
		if mk.isName {
			curModule = mk.name
			continue
		}
		if curModule == "" {
			continue
		}
		out = append(out, ExpoExport{Module: curModule, Method: mk.name, Async: mk.async, Offset: mk.off})
	}
	return out
}

func EmitExpoModuleNodes(src []byte, filePath, language, fileID string, result *basetypes.ExtractionResult, seen map[string]bool) {
	for _, ex := range ExtractExpoModules(src) {
		line := LineAt(src, ex.Offset)
		dedupKey := filePath + "/" + ex.Module + "/" + ex.Method
		if seen[dedupKey] {
			continue
		}
		seen[dedupKey] = true
		id := basetypes.ToNode{
			FilePath:   filePath,
			Name:       ex.Method,
			NodeKind:   basetypes.KindMethod,
			StartLine:  line,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
		node := &basetypes.Node{
			ID:        id,
			Kind:      basetypes.KindMethod,
			Name:      ex.Method,
			FilePath:  filePath,
			StartLine: line,
			EndLine:   line,
			Language:  language,
			Meta: map[string]any{
				"expo_module": ex.Module,
				"expo_method": ex.Method,
				"expo_async":  ex.Async,
			},
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       fileID,
			To:         node.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: filePath,
			Line:       line,
		}
		result.AddEdge(edge)
	}
}
