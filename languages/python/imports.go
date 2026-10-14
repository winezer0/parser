package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PyHandler) emitImport(
	stmt *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	imports map[string]string,
) {
	name, alias := pyImportNameAndAlias(stmt, src)
	if name == "" {
		return
	}
	line := int(stmt.StartPoint().Row) + 1
	importSource := pyImportSource(name)
	name, importSource = em.ApplyImportContext(name, importSource)
	displayName := name
	if i := strings.LastIndex(name, "."); i >= 0 {
		displayName = name[i+1:]
	}
	localName := displayName
	if alias != "" {
		localName = alias
	} else if i := strings.IndexByte(name, '.'); i >= 0 {
		localName = name[:i]
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: name, ImportPath: name, LocalName: localName, ImportedName: "", UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, name, "", basetypes.ImportBindingKindPackage), StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(stmt.StartPoint().Column), BindingKind: basetypes.ImportBindingKindPackage, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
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
	em *tsemitter.NodeEmitter,
	imports map[string]string,
) {
	moduleCap := stmt.ChildByFieldName("module_name")
	if moduleCap == nil {
		return
	}
	module := moduleCap.Content(src)
	bindings := pyImportFromBindings(stmt, src)
	line := int(moduleCap.StartPoint().Row) + 1
	importSource := pyImportSource(module)
	module, importSource = em.ApplyImportContext(module, importSource)
	if len(bindings) == 0 && pyImportFromHasWildcard(stmt, src) {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: moduleCap.Content(src), ImportPath: module, ImportedName: "*",
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguagePython, module, "*", basetypes.ImportBindingKindWildcard),
			StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(moduleCap.StartPoint().Column), BindingKind: basetypes.ImportBindingKindWildcard,
			ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
		})
	}
	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = binding.Alias
		}
		if importedName != "*" {
			em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: moduleCap.Content(src), ImportPath: module, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, module, importedName, basetypes.ImportBindingKindNamed), StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(moduleCap.StartPoint().Column), BindingKind: basetypes.ImportBindingKindNamed, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
		}
	}
	_pyImportFromWalkChildren(stmt, src, module, imports)
}

func pyImportFromHasWildcard(stmt *sitter.Node, src []byte) bool {
	if stmt == nil {
		return false
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child != nil && child.Type() == "wildcard_import" {
			return strings.TrimSpace(child.Content(src)) == "*"
		}
	}
	return false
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

// pyModuleShadowsImport compares module writes against the latest preceding import evidence.
func pyModuleShadowsImport(scope, call *sitter.Node, name string, src []byte, bindings []basetypes.ImportBindingFact) bool {
	shadowed := false
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil || node.StartByte() >= call.StartByte() {
			return
		}
		kind := node.Type()
		if _, ok := pyDirectImportBinding(node, bindings, name); ok && node.Parent().Type() == "module" {
			shadowed = false
		}
		definition := kind == "function_definition" || kind == "class_definition" || kind == "lambda"
		var target *sitter.Node
		if definition {
			target = node.ChildByFieldName("name")
		}
		if kind == "assignment" {
			target = node.ChildByFieldName("left")
		}
		if target != nil && target.Type() == "identifier" && target.Content(src) == name {
			shadowed = true
		}
		if definition {
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(scope)
	return shadowed
}

// pyDirectImportBinding matches import evidence to its AST occurrence.
func pyDirectImportBinding(node *sitter.Node, bindings []basetypes.ImportBindingFact, name string) (basetypes.ImportBindingFact, bool) {
	if (node.Type() != "import_statement" && node.Type() != "import_from_statement") || node.Parent() == nil {
		return basetypes.ImportBindingFact{}, false
	}
	start, end := node.StartPoint(), node.EndPoint()
	startLine, endLine := basetypes.SourceLineFromTreeSitterRow(start.Row), basetypes.SourceLineFromTreeSitterRow(end.Row)
	for _, binding := range bindings {
		if binding.LocalName != name || binding.StartLine < startLine || binding.StartLine > endLine {
			continue
		}
		if binding.StartLine == startLine && binding.StartCol < basetypes.SourceColumnFromTreeSitterColumn(start.Column) {
			continue
		}
		if binding.StartLine == endLine && binding.StartCol >= basetypes.SourceColumnFromTreeSitterColumn(end.Column) {
			continue
		}
		return binding, true
	}
	return basetypes.ImportBindingFact{}, false
}

// lookupPyImport selects the nearest preceding direct import and its original symbol together.
func lookupPyImport(name string, call *sitter.Node, imports map[string]string, bindings []basetypes.ImportBindingFact) (string, string, bool) {
	for scope := call; scope != nil; scope = scope.Parent() {
		body := scope
		if scope.Type() == "function_definition" {
			body = scope.ChildByFieldName("body")
		} else if scope.Type() != "module" {
			continue
		}
		if body == nil {
			continue
		}
		var latest basetypes.ImportBindingFact
		found := false
		for i := 0; i < int(body.NamedChildCount()); i++ {
			child := body.NamedChild(i)
			if child.EndByte() > call.StartByte() {
				continue
			}
			if binding, ok := pyDirectImportBinding(child, bindings, name); ok {
				latest, found = binding, true
			}
		}
		if found {
			symbol := latest.ImportedName
			if symbol == "" {
				symbol = name
			}
			return latest.ImportPath, symbol, true
		}
	}
	importPath, ok := imports[name]
	for _, binding := range bindings {
		if ok && binding.LocalName == name && binding.ImportPath == importPath && binding.ImportedName != "" {
			return importPath, binding.ImportedName, true
		}
	}
	return importPath, name, ok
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
				imports[name] = module
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					imports[alias] = module
				}
			}
		}
	}
}

func pyImportSource(path string) basetypes.ModuleClass {
	if isExternalPyImport(path) {
		return basetypes.ModuleDependency
	}
	return basetypes.ModuleStandardLibrary
}
