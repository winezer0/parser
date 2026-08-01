package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

var (
	fabricCodegenRe = regexp.MustCompile(`codegenNativeComponent\s*(?:<[^>]*>)?\s*\(\s*['"]([^'"]+)['"]`)
	fabricEventRe   = regexp.MustCompile(`(?m)^\s*(\w+)\??\s*:\s*(?:Direct|Bubbling)EventHandler\s*<`)
)

// EmitFabricComponentNodes emits React Native Fabric component nodes and defined edges.
func EmitFabricComponentNodes(src []byte, em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	filePath := em.FilePath
	language := em.Language
	fileID := em.FileID
	result := em.Result
	s := string(src)
	comp := fabricCodegenRe.FindStringSubmatch(s)
	if comp == nil {
		return
	}
	component := comp[1]
	line := LineAt(src, fabricCodegenRe.FindStringIndex(s)[0])
	var events []string
	for _, m := range fabricEventRe.FindAllStringSubmatch(s, -1) {
		events = append(events, m[1])
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindType,
		Name:      component,
		FilePath:  filePath,
		StartLine: line,
		EndLine:   line,
		Language:  language,
		Meta:      map[string]any{basetypes.MetaFabricComponent: component},
	}
	if len(events) > 0 {
		node.Meta[basetypes.MetaFabricEvents] = events
	}
	node = em.PrepareNode(node)
	result.AddNode(node)
	edge := &basetypes.Edge{
		From: fileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: line,
	}
	result.AddEdge(em.PrepareEdge(edge))
}
