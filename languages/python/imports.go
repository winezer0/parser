package python

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PyHandler) emitImport(
	stmt *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	imports map[string]string,
) {
	name, alias := pyImportNameAndAlias(stmt, src)
	if name == "" {
		return
	}
	line := int(stmt.StartPoint().Row) + 1
	displayName := name
	if i := strings.LastIndex(name, "."); i >= 0 {
		displayName = name[i+1:]
	}
		importNodeID := basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
	meta := map[string]any{
		basetypes.MetaPath:       name,
		basetypes.MetaIsExternal: isExternalPyImport(name),
	}
	if alias != "" {
		meta["alias"] = alias
	}
	node := &basetypes.Node{
		ID: importNodeID, Kind: basetypes.KindImport, Name: displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line,
		Language: basetypes.LanguagePython,
		Meta:     meta,
	}
	em.AddNodeObj(node)
	edge := &basetypes.Edge{
		From: em.FileID, To: importNodeID, Kind: basetypes.EdgeContains,
		SourceFile: em.FilePath, Line: line,
	}
	em.AddEdgeObj(edge)
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: name, Name: name, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false, Alias: alias}
	importEdge := basetypes.MakeEdge(em.FileID, importToNode, basetypes.EdgeImports, em.FilePath, line)
	importEdge.Alias = alias
	em.AddEdgeObj(importEdge)
	firstSegment := displayName
	if alias != "" {
		firstSegment = alias
	} else if i := strings.IndexByte(name, '.'); i >= 0 {
		firstSegment = name[:i]
	}
	if _, exists := imports[firstSegment]; !exists {
		imports[firstSegment] = name
	}
}

func pyImportNameAndAlias(stmt *sitter.Node, src []byte) (string, string) {
	if stmt == nil {
		return "", ""
	}
	if nameNode := stmt.ChildByFieldName("name"); nameNode != nil && nameNode.Type() == "dotted_name" {
		return nameNode.Content(src), ""
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "dotted_name":
			return child.Content(src), ""
		case "aliased_import":
			var modulePath, alias string
			for j := 0; j < int(child.NamedChildCount()); j++ {
				part := child.NamedChild(j)
				if part == nil {
					continue
				}
				switch part.Type() {
				case "dotted_name":
					modulePath = part.Content(src)
				case "identifier":
					alias = part.Content(src)
				}
			}
			if modulePath != "" {
				return modulePath, alias
			}
		}
	}
	return "", ""
}

type pyImportBinding struct {
	ImportedName string
	Alias        string
}

func (h *PyHandler) emitImportFrom(
	stmt *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	imports map[string]string,
) {
	moduleCap := stmt.ChildByFieldName("module_name")
	if moduleCap == nil {
		return
	}
	module := moduleCap.Content(src)
	bindings := pyImportFromBindings(stmt, src)
	primaryAlias := ""
	if len(bindings) > 0 {
		primaryAlias = bindings[0].Alias
	}
	line := int(moduleCap.StartPoint().Row) + 1
	importNodeID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       module,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{
		basetypes.MetaPath:       module,
		basetypes.MetaIsExternal: isExternalPyImport(module),
	}
	if primaryAlias != "" {
		meta["alias"] = primaryAlias
	}
	node := &basetypes.Node{
		ID: importNodeID, Kind: basetypes.KindImport, Name: module,
		FilePath: em.FilePath, StartLine: line, EndLine: line,
		Language: basetypes.LanguagePython,
		Meta:     meta,
	}
	em.AddNodeObj(node)
	containsEdge := &basetypes.Edge{
		From: em.FileID, To: importNodeID, Kind: basetypes.EdgeContains,
		SourceFile: em.FilePath, Line: line,
	}
	em.AddEdgeObj(containsEdge)
	moduleToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: module, Name: module, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false}
	edge := basetypes.MakeEdge(em.FileID, moduleToNode, basetypes.EdgeImports, em.FilePath, line)
	em.AddEdgeObj(edge)
	for _, binding := range bindings {
		bindingToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: module, Name: binding.ImportedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false, Alias: binding.Alias}
		bindingEdge := basetypes.MakeEdge(em.FileID, bindingToNode, basetypes.EdgeImports, em.FilePath, line)
		bindingEdge.Alias = binding.Alias
		em.AddEdgeObj(bindingEdge)
	}
	_pyImportFromWalkChildren(stmt, src, module, imports)
}

func pyImportFromBindings(stmt *sitter.Node, src []byte) []pyImportBinding {
	var bindings []pyImportBinding
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "dotted_name":
			if i == 0 {
				continue
			}
			name := child.Content(src)
			if name != "" {
				bindings = append(bindings, pyImportBinding{ImportedName: name, Alias: name})
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					bindings = append(bindings, pyImportBinding{ImportedName: name, Alias: alias})
				}
			}
		}
	}
	return bindings
}

func lookupPyImport(name string, imports map[string]string) (string, bool) {
	if name == "" {
		return "", false
	}
	importPath, ok := imports[name]
	return importPath, ok
}

func _pyImportFromWalkChildren(
	stmt *sitter.Node, src []byte, module string,
	imports map[string]string,
) {
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		ct := child.Type()
		if ct == "dotted_name" && i == 0 {
			continue
		}
		if ct == "wildcard_import" {
			continue
		}
		switch ct {
		case "dotted_name":
			name := child.Content(src)
			if name != "" {
				imports[name] = module + "." + name
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					imports[alias] = module + "." + name
				}
			}
		}
	}
}

func (h *PyHandler) emitImportFromRelative(
	stmt *sitter.Node, relNode *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	imports map[string]string,
) {
	if relNode == nil {
		return
	}
	dots := 0
	modPath := ""
	for i := 0; i < int(relNode.NamedChildCount()); i++ {
		child := relNode.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "import_prefix":
			dots += strings.Count(child.Content(src), ".")
		case "dotted_name":
			modPath = child.Content(src)
		}
	}
	if dots == 0 {
		for i := 0; i < int(relNode.ChildCount()); i++ {
			child := relNode.Child(i)
			if child != nil && child.Type() == "." {
				dots++
			}
		}
	}
	if dots == 0 {
		return
	}
	stem := pyResolveRelativeStem(em.FilePath, dots, modPath)
	if stem == "" {
		return
	}
	line := int(relNode.StartPoint().Row) + 1
	relPath := relNode.Content(src)
	moduleSeen := false
	emittedSub := map[string]bool{}
	emitImportEdge := func(toNode basetypes.ToNode, alias string) {
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         toNode.ToNodeID(),
			Kind:       basetypes.EdgeImports,
			SourceFile: em.FilePath,
			Line:       line,
			Alias:      alias,
		}
		em.AddEdgeObj(edge)
	}
	emitSubmodule := func(name, alias string) {
		if modPath != "" || name == "" {
			return
		}
		subStem := stem + "/" + name
		if emittedSub[subStem] {
			return
		}
		emittedSub[subStem] = true
	importNodeID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()

		meta := map[string]any{
			basetypes.MetaPath:       name,
			basetypes.MetaIsExternal: false,
		}
		if alias != "" {
			meta["alias"] = alias
		}
		node := &basetypes.Node{
			ID: importNodeID, Kind: basetypes.KindImport, Name: name,
			FilePath: em.FilePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguagePython,
			Meta:     meta,
		}
		em.AddNodeObj(node)
		edge := &basetypes.Edge{
			From: em.FileID, To: importNodeID, Kind: basetypes.EdgeContains,
			SourceFile: em.FilePath, Line: line,
		}
		em.AddEdgeObj(edge)
		toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: subStem, Name: name, ImportType: basetypes.ImportTypeModule, IsResolved: true}
		toNode.Source = basetypes.SourceLocal
		toNode.Language = basetypes.LanguagePython
		toNode.Alias = alias
		emitImportEdge(toNode, alias)
	}
	if modPath != "" {
		importNodeID := basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       relPath,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
		node := &basetypes.Node{
			ID: importNodeID, Kind: basetypes.KindImport, Name: relPath,
			FilePath: em.FilePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguagePython,
			Meta:     map[string]any{basetypes.MetaPath: relPath, basetypes.MetaIsExternal: false},
		}
		em.AddNodeObj(node)
		edge := &basetypes.Edge{
			From: em.FileID, To: importNodeID, Kind: basetypes.EdgeContains,
			SourceFile: em.FilePath, Line: line,
		}
		em.AddEdgeObj(edge)
		toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: stem, Name: "", ImportType: basetypes.ImportTypeModule, IsResolved: true}
		toNode.Source = basetypes.SourceLocal
		toNode.Language = basetypes.LanguagePython
		emitImportEdge(toNode, "")
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "relative_import":
			moduleSeen = true
			continue
		case "dotted_name":
			if !moduleSeen {
				moduleSeen = true
				continue
			}
			name := child.Content(src)
			if modPath != "" {
				imports[name] = stem
			} else if name != "" {
				imports[name] = stem + "/" + name
				emitSubmodule(name, "")
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					if modPath != "" {
						imports[alias] = stem + "/" + name
					} else {
						imports[alias] = stem + "/" + name
						emitSubmodule(name, alias)
					}
				}
			}
		}
	}
}

func pyResolveRelativeStem(filePath string, dots int, modPath string) string {
	dir := filepath.Dir(filepath.ToSlash(filePath))
	if dir == "." {
		dir = ""
	}
	var parts []string
	if dir != "" {
		parts = strings.Split(dir, "/")
	}
	for i := 1; i < dots; i++ {
		if len(parts) == 0 {
			return ""
		}
		parts = parts[:len(parts)-1]
	}
	stem := strings.Join(parts, "/")
	if modPath != "" {
		modPath = strings.ReplaceAll(modPath, ".", "/")
		if stem == "" {
			stem = modPath
		} else {
			stem = stem + "/" + modPath
		}
	}
	return stem
}
