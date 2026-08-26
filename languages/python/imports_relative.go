package python

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PyHandler) emitImportFromRelative(
	stmt *sitter.Node, relNode *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	imports map[string]string,
) {
	info, ok := pyRelativeImportInfoFromNode(em.FilePath, relNode, src)
	if !ok {
		return
	}
	emitter := &pyRelativeImportEmitter{
		em:         em,
		imports:    imports,
		info:       info,
		emittedSub: map[string]bool{},
	}
	if info.modPath != "" {
		emitter.emitModuleImportNode()
	}
	emitter.collectImportBindings(stmt, src)
}

type pyRelativeImportInfo struct {
	dots    int
	modPath string
	stem    string
	relPath string
	line    int
}

type pyRelativeImportEmitter struct {
	em         *tsemitter.NodeEmitter
	imports    map[string]string
	info       pyRelativeImportInfo
	emittedSub map[string]bool
}

func pyRelativeImportInfoFromNode(filePath string, relNode *sitter.Node, src []byte) (pyRelativeImportInfo, bool) {
	if relNode == nil {
		return pyRelativeImportInfo{}, false
	}
	dots, modPath := pyParseRelativeImport(relNode, src)
	if dots == 0 {
		return pyRelativeImportInfo{}, false
	}
	stem := pyResolveRelativeStem(filePath, dots, modPath)
	if stem == "" {
		return pyRelativeImportInfo{}, false
	}
	return pyRelativeImportInfo{
		dots:    dots,
		modPath: modPath,
		stem:    stem,
		relPath: relNode.Content(src),
		line:    int(relNode.StartPoint().Row) + 1,
	}, true
}

func pyParseRelativeImport(relNode *sitter.Node, src []byte) (int, string) {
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
		dots = pyCountRelativeDots(relNode)
	}
	return dots, modPath
}

func pyCountRelativeDots(relNode *sitter.Node) int {
	dots := 0
	for i := 0; i < int(relNode.ChildCount()); i++ {
		child := relNode.Child(i)
		if child != nil && child.Type() == "." {
			dots++
		}
	}
	return dots
}

func (e *pyRelativeImportEmitter) collectImportBindings(stmt *sitter.Node, src []byte) {
	moduleSeen := false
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
			e.handleDottedBinding(child.Content(src))
		case "aliased_import":
			e.handleAliasedBinding(child, src)
		}
	}
}

func (e *pyRelativeImportEmitter) handleDottedBinding(name string) {
	if e.info.modPath != "" {
		e.imports[name] = e.info.stem
		return
	}
	if name == "" {
		return
	}
	e.imports[name] = e.info.stem + "/" + name
	e.emitSubmodule(name, "")
}

func (e *pyRelativeImportEmitter) handleAliasedBinding(child *sitter.Node, src []byte) {
	nameNode := child.ChildByFieldName("name")
	aliasNode := child.ChildByFieldName("alias")
	if nameNode == nil || aliasNode == nil {
		return
	}
	name := nameNode.Content(src)
	alias := aliasNode.Content(src)
	if name == "" || alias == "" {
		return
	}
	e.imports[alias] = e.info.stem + "/" + name
	if e.info.modPath == "" {
		e.emitSubmodule(name, alias)
	}
}

func (e *pyRelativeImportEmitter) emitModuleImportNode() {
	node := e.newImportNode(e.info.relPath, e.info.relPath, "")
	e.em.Result.AddNode(e.em.PrepareNode(node))
	e.emitContainsEdge(node.ID)
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindImport,
		PkgName:    e.info.stem,
		Name:       "",
		ImportType: basetypes.ImportTypeModule,
		IsResolved: true,
	}
	toNode.Language = basetypes.LanguagePython
	edge := &basetypes.Edge{
		From: e.em.FileID, To: basetypes.ToNodeIDWithContext(toNode, e.em.Context),
		Kind: basetypes.EdgeImports, TargetModuleClass: basetypes.ModuleLocalProject, ResolutionState: basetypes.ResolutionUnresolved,
		ResolutionEvidence: basetypes.EvidenceExplicitImport, SourceFile: e.em.FilePath,
		Line: e.info.line, Meta: map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindSideEffect},
	}
	e.em.Result.AddEdge(e.em.PrepareEdge(edge))
}

func (e *pyRelativeImportEmitter) emitSubmodule(name, alias string) {
	if e.info.modPath != "" || name == "" {
		return
	}
	subStem := e.info.stem + "/" + name
	if e.emittedSub[subStem] {
		return
	}
	e.emittedSub[subStem] = true
	node := e.newImportNode(name, name, alias)
	e.em.Result.AddNode(e.em.PrepareNode(node))
	e.emitContainsEdge(node.ID)
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindImport,
		PkgName:    subStem,
		Name:       name,
		ImportType: basetypes.ImportTypeModule,
		IsResolved: true,
	}
	toNode.Language = basetypes.LanguagePython
	toNode.Alias = alias
	e.emitImportEdge(toNode, alias, basetypes.ModuleLocalProject)
}

func (e *pyRelativeImportEmitter) newImportNode(name, metaPath, alias string) *basetypes.Node {
	meta := basetypes.ApplyImportClassificationMeta(map[string]any{
		basetypes.MetaPath: metaPath,
	}, basetypes.ModuleLocalProject)
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      name,
		FilePath:  e.em.FilePath,
		StartLine: e.info.line,
		EndLine:   e.info.line,
		Language:  basetypes.LanguagePython,
		Meta:      meta,
	}
	e.em.PrepareNode(node)
	return node
}

func (e *pyRelativeImportEmitter) emitContainsEdge(nodeID string) {
	edge := &basetypes.Edge{
		From:       e.em.FileID,
		To:         nodeID,
		Kind:       basetypes.EdgeContains,
		SourceFile: e.em.FilePath,
		Line:       e.info.line,
	}
	e.em.Result.AddEdge(e.em.PrepareEdge(edge))
}

func (e *pyRelativeImportEmitter) emitImportEdge(toNode basetypes.ToNode, alias string, source basetypes.ModuleClass) {
	edge := &basetypes.Edge{
		From:       e.em.FileID,
		To:         basetypes.ToNodeIDWithContext(toNode, e.em.Context),
		Kind:       basetypes.EdgeImports,
		SourceFile: e.em.FilePath,
		Line:       e.info.line,
		Alias:      alias,
	}
	basetypes.ImportTargetClassification(source).ApplyToEdge(edge)
	e.em.Result.AddEdge(e.em.PrepareEdge(edge))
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
