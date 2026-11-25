package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *TSHandler) emitReExport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["reexport.path"]
	if pathCap == nil {
		return
	}
	path := tsStaticStringArg(pathCap.Node, src)
	if path == "" {
		return
	}
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
	importSource := tsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	for _, binding := range tsReExportBindings(m.Captures["reexport.def"].Node, src) {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path,
			ImportedName: binding.imported, ExportedName: binding.exported,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, binding.imported, basetypes.ImportBindingKindReExport),
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindReExport,
			ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
		})
	}
}

type tsReExportBinding struct{ imported, exported string }

// tsReExportBindings reads named and namespace exports from syntax fields.
func tsReExportBindings(node *sitter.Node, src []byte) []tsReExportBinding {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "namespace_export":
			for j := 0; j < int(child.NamedChildCount()); j++ {
				name := child.NamedChild(j)
				if name != nil && name.Type() == "identifier" {
					return []tsReExportBinding{{imported: "*", exported: name.Content(src)}}
				}
			}
		case "export_clause":
			var result []tsReExportBinding
			for j := 0; j < int(child.NamedChildCount()); j++ {
				specifier := child.NamedChild(j)
				if specifier == nil || specifier.Type() != "export_specifier" {
					continue
				}
				name := tsReExportName(specifier.ChildByFieldName("name"), src)
				aliasNode := specifier.ChildByFieldName("alias")
				alias := name
				if aliasNode != nil {
					alias = tsReExportName(aliasNode, src)
				}
				if name != "" && alias != "" {
					result = append(result, tsReExportBinding{imported: name, exported: alias})
				}
			}
			return result
		}
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "*" {
			return []tsReExportBinding{{imported: "*", exported: "*"}}
		}
	}
	return nil
}

// tsReExportName requires an exact identifier or literal export name.
func tsReExportName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "identifier" {
		return node.Content(src)
	}
	if node.Type() == "string" {
		return tsStaticStringArg(node, src)
	}
	return ""
}
