package reactnative

import (
	"regexp"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var (
	expoNameRe     = regexp.MustCompile(`\bName\s*\(\s*"([^"]+)"`)
	expoFunctionRe = regexp.MustCompile(`\b(Async)?Function\s*\(\s*"([^"]+)"`)
)

// ExpoExport describes the methods exposed by the Expo Module.
type ExpoExport struct {
	Module string
	Method string
	Async  bool
	Offset int
}

// ExtractExpoModules extracts Expo Module method exposure information from Swift source code.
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

// EmitExpoModuleNodes emits Expo Module method nodes and file definition edges.
func EmitExpoModuleNodes(src []byte, em *tsemitter.NodeEmitter, seen map[string]bool) {
	if em == nil || em.Result == nil {
		return
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	filePath := em.FilePath
	language := em.Language
	fileID := em.FileID
	result := em.Result
	for _, ex := range ExtractExpoModules(src) {
		line := srcutils.LineAt(src, ex.Offset)
		dedupKey := filePath + "/" + ex.Module + "/" + ex.Method
		if seen[dedupKey] {
			continue
		}
		seen[dedupKey] = true
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindMethod, Name: ex.Method, FilePath: filePath,
			StartLine: line, EndLine: line, Language: language,
			Meta: map[string]any{
				basetypes.MetaExpoModule: ex.Module,
				basetypes.MetaExpoMethod: ex.Method,
				basetypes.MetaExpoAsync:  ex.Async,
			},
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
			Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: line,
		}))
	}
}
