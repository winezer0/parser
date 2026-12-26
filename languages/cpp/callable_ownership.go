package cpp

import (
	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/modelutils/callsyntax"
	sitter "github.com/winezer0/parser/tsitter"
)

// buildCppFunctionBodies associates complete callable syntax by exact declaration tokens.
func buildCppFunctionBodies(root *sitter.Node, result *basetypes.ExtractionResult) *functions.FunctionBodyIndex {
	index := &functions.FunctionBodyIndex{ByID: make(map[string]functions.FunctionBody)}
	if result == nil {
		return index
	}
	identities := make(map[basetypes.LexicalPosition]string)
	definitions := make(map[string]*basetypes.Node)
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod {
			continue
		}
		at := basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}
		if previous, exists := identities[at]; exists && previous != node.ID {
			identities[at] = ""
			continue
		}
		identities[at] = node.ID
		definitions[node.ID] = node
	}
	walkCppNodes(root, func(node *sitter.Node) bool {
		if node.Type() != "function_definition" {
			return true
		}
		token := cpplexical.DeclaratorIdentifier(node.ChildByFieldName("declarator"))
		owner := identities[cpplexical.Position(token)]
		if owner != "" && node.ChildByFieldName("body") != nil {
			if mode := callsyntax.CallableExecution(node, basetypes.LanguageCpp, nil); mode != "" {
				definition := definitions[owner]
				if definition.Meta == nil {
					definition.Meta = make(map[string]any)
				}
				definition.Meta[basetypes.MetaCallableExecution] = mode
			}
			index.Order = append(index.Order, owner)
			index.ByID[owner] = functions.FunctionBody{Declaration: node, Body: node.ChildByFieldName("body"), StartLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)}
		}
		return true
	})
	return index
}
