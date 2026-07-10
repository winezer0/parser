package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

type tsImportBinding struct {
	ImportedName string
	Alias        string
}

func tsCollectChildren(node *sitter.Node, t string) []*sitter.Node {
	var out []*sitter.Node
	if node == nil {
		return out
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == t {
			out = append(out, c)
		}
	}
	return out
}

func tsFindChildByType(node *sitter.Node, t string) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == t {
			return c
		}
	}
	return nil
}

func tsImportBindings(importNode *sitter.Node, src []byte) []tsImportBinding {
	var bindings []tsImportBinding
	if importNode == nil {
		return bindings
	}
	if clause := tsFindChildByType(importNode, "import_clause"); clause != nil {
		for i := 0; i < int(clause.NamedChildCount()); i++ {
			child := clause.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "identifier":
				bindings = append(bindings, tsImportBinding{ImportedName: "default", Alias: child.Content(src)})
			case "namespace_import":
				if id := tsFindChildByType(child, "identifier"); id != nil {
					bindings = append(bindings, tsImportBinding{ImportedName: "*", Alias: id.Content(src)})
				}
			case "named_imports":
				for _, spec := range tsCollectChildren(child, "import_specifier") {
					var ids []*sitter.Node
					for j := 0; j < int(spec.NamedChildCount()); j++ {
						if id := spec.NamedChild(j); id != nil && id.Type() == "identifier" {
							ids = append(ids, id)
						}
					}
					if len(ids) == 0 {
						continue
					}
					binding := tsImportBinding{ImportedName: ids[0].Content(src), Alias: ids[0].Content(src)}
					if len(ids) > 1 {
						binding.Alias = ids[1].Content(src)
					}
					bindings = append(bindings, binding)
				}
			}
		}
	}
	return bindings
}

func (h *TSHandler) emitImport(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, imports map[string]string) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importNodeID := basetypes.BuildNodeID(em.FilePath, line, 0, basetypes.KindImport, path, em.PkgName, "", nil)
	node := &basetypes.Node{
		ID: importNodeID, Kind: basetypes.KindImport, Name: path,
		FilePath: em.FilePath, StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageTypeScript,
		Meta: map[string]any{basetypes.MetaPath: path, basetypes.MetaIsExternal: !strings.HasPrefix(path, ".")},
	}
	em.Result.AddNode(node)
	bindings := tsImportBindings(m.Captures["import.def"].Node, src)
	if len(bindings) > 0 && bindings[0].Alias != "" {
		em.Result.Nodes[len(em.Result.Nodes)-1].Meta[basetypes.MetaAlias] = bindings[0].Alias
	}
	containsToNode := basetypes.ToNode{ID: importNodeID, IsResolved: true}
	containsEdge := basetypes.MakeEdge(em.FileID, containsToNode, basetypes.EdgeContains, em.FilePath, line)
	em.Result.AddEdge(containsEdge)
	importToNode := basetypes.MakeToNodeImport(path, basetypes.LanguageTypeScript, basetypes.ImportTypeModule)
	importEdge := basetypes.MakeEdge(em.FileID, importToNode, basetypes.EdgeImports, em.FilePath, line)
	em.Result.AddEdge(importEdge)
	for _, binding := range bindings {
		if binding.Alias != "" {
			imports[binding.Alias] = path
		}
		if binding.ImportedName == "default" {
			toNode3 := basetypes.MakeToNodeImport(path, basetypes.LanguageTypeScript, basetypes.ImportTypeModule)
			edge3 := basetypes.MakeEdge(em.FileID, toNode3, basetypes.EdgeImports, em.FilePath, line)
			edge3.Alias = binding.Alias
			em.Result.AddEdge(edge3)
			continue
		}
		toNode := basetypes.MakeToNodeImport(path, basetypes.LanguageTypeScript, basetypes.ImportTypeModule)
		toNode.Name = binding.ImportedName //TODO 检查这个代码为什么要这么做
		edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
		if binding.Alias != "" && binding.Alias != binding.ImportedName {
			edge.Alias = binding.Alias
		}
		em.Result.AddEdge(edge)
	}
	if len(bindings) == 0 {
		displayName := path
		if i := strings.LastIndex(path, "/"); i >= 0 {
			displayName = path[i+1:]
		}
		imports[displayName] = path
	}
}
