package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsitter"
)

// annotateCallableExecution binds native async modifiers to exact emitted definitions in one syntax walk.
func annotateCallableExecution(root *tsitter.Node, result *basetypes.ExtractionResult, language string, source []byte) {
	switch language {
	case basetypes.LanguagePython, basetypes.LanguageRust, basetypes.LanguageJavaScript, basetypes.LanguageTypeScript, basetypes.LanguageCSharp:
	default:
		return
	}
	definitions := make(map[basetypes.LexicalPosition][]*basetypes.Node)
	for _, node := range result.Nodes {
		if basetypes.IsCallableNodeKind(node.Kind) && node.StartLine > 0 && node.StartCol > 0 {
			position := basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}
			definitions[position] = append(definitions[position], node)
		}
	}
	var visit func(*tsitter.Node)
	visit = func(syntax *tsitter.Node) {
		if syntax == nil {
			return
		}
		mode := callsyntax.CallableExecution(syntax, language, source)
		if mode != "" {
			position := basetypes.LexicalPosition{Line: int(syntax.StartPoint().Row) + 1, Column: basetypes.SourceColumnFromTreeSitterColumn(syntax.StartPoint().Column)}
			bound := false
			for _, node := range definitions[position] {
				bound = annotateAsyncDefinition(node, syntax, mode) || bound
			}
			if !bound {
				result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticAsyncExecutionUnproven, Message: "Native async syntax has no exact callable definition; execution ownership remains unknown", FilePath: result.Quality.FilePath, Line: position.Line, Column: position.Column, Symbol: syntax.Type()})
				result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
			}
		}
		for i := 0; i < int(syntax.NamedChildCount()); i++ {
			visit(syntax.NamedChild(i))
		}
	}
	visit(root)
}

// annotateAsyncDefinition requires the exact syntax extent, not a nearby declaration or name.
func annotateAsyncDefinition(node *basetypes.Node, syntax *tsitter.Node, mode string) bool {
	if node.EndLine != int(syntax.EndPoint().Row)+1 || node.EndCol != basetypes.SourceColumnFromTreeSitterColumn(syntax.EndPoint().Column) {
		return false
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	node.Meta[basetypes.MetaCallableExecution] = mode
	return true
}
