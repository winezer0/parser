package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

var (
	fabricCodegenRe = regexp.MustCompile(`codegenNativeComponent\s*(?:<[^>]*>)?\s*\(\s*['"]([^'"]+)['"]`)
	fabricEventRe   = regexp.MustCompile(`(?m)^\s*(\w+)\??\s*:\s*(?:Direct|Bubbling)EventHandler\s*<`)
)

func EmitFabricComponentNodes(src []byte, filePath, language, fileID string, result *basetypes.ExtractionResult) {
	s := string(src)
	comp := fabricCodegenRe.FindStringSubmatch(s)
	if comp == nil {
		return
	}
	component := comp[1]
	line := LineAt(src, fabricCodegenRe.FindStringIndex(s)[0])
	id := basetypes.ToNode{
		FilePath:   filePath,
		Name:       component,
		NodeKind:   basetypes.KindType,
		StartLine:  line,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()

	var events []string
	for _, m := range fabricEventRe.FindAllStringSubmatch(s, -1) {
		events = append(events, m[1])
	}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: component,
		FilePath: filePath, StartLine: line, EndLine: line,
		Language: language,
		Meta:     map[string]any{basetypes.MetaFabricComponent: component},
	}
	if len(events) > 0 {
		node.Meta["fabric_events"] = events
	}
	result.AddNode(node)
	edge := &basetypes.Edge{
		From: fileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: line,
	}
	result.AddEdge(edge)
}
