package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

type rustAliasMap map[string]string

type rustUseInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	bindingKind  string
	isExternal   bool
	source       basetypes.ModuleClass
}

func parseRustUse(text string) rustUseInfo {
	infos := parseRustUses(text)
	if len(infos) == 0 {
		return rustUseInfo{}
	}
	return infos[0]
}

// parseRustUses expands Rust use groups into one structured binding per leaf.
// It deliberately preserves the exact module path and never guesses from a
// basename when a group or wildcard cannot identify a single symbol.
func parseRustUses(text string) []rustUseInfo {
	raw := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "use"), ";"))
	if raw == "" {
		return nil
	}
	leaves := expandRustUsePath(raw)
	infos := make([]rustUseInfo, 0, len(leaves))
	for _, leaf := range leaves {
		path := strings.TrimSpace(leaf)
		alias := ""
		if idx := strings.LastIndex(path, " as "); idx >= 0 {
			alias = strings.TrimSpace(path[idx+4:])
			path = strings.TrimSpace(path[:idx])
		}
		if path == "" {
			continue
		}
		importedName := normalizeRustTypeName(path)
		if idx := strings.LastIndex(importedName, "::"); idx >= 0 {
			importedName = strings.TrimSpace(importedName[idx+2:])
		}
		bindingKind := basetypes.ImportBindingKindNamed
		if importedName == "*" {
			bindingKind = basetypes.ImportBindingKindWildcard
		}
		info := rustUseInfo{
			path: path, importedName: importedName, alias: alias,
			bindingKind: bindingKind, source: rustImportSource(path),
		}
		info.isExternal = basetypes.IsExternalModuleClass(info.source)
		info.displayName = importedName
		if info.alias != "" {
			info.displayName = info.alias
		}
		infos = append(infos, info)
	}
	return infos
}

func expandRustUsePath(raw string) []string {
	raw = strings.TrimSpace(raw)
	open := strings.Index(raw, "{")
	if open < 0 || !strings.HasSuffix(raw, "}") {
		return []string{raw}
	}
	close := matchingRustBrace(raw, open)
	if close != len(raw)-1 {
		return []string{raw}
	}
	prefix := strings.TrimSuffix(strings.TrimSpace(raw[:open]), "::")
	body := raw[open+1 : close]
	parts := splitRustUseItems(body)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			for _, nested := range expandRustUsePath(prefix + "::" + part) {
				result = append(result, nested)
			}
			continue
		}
		if prefix == "" {
			result = append(result, part)
		} else {
			result = append(result, prefix+"::"+part)
		}
	}
	return result
}

func matchingRustBrace(value string, open int) int {
	depth := 0
	for i := open; i < len(value); i++ {
		switch value[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitRustUseItems(value string) []string {
	depth := 0
	start := 0
	result := make([]string, 0)
	for i, r := range value {
		switch r {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				result = append(result, value[start:i])
				start = i + 1
			}
		}
	}
	result = append(result, value[start:])
	return result
}

func rustImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, "crate::") || strings.HasPrefix(path, "super::") || strings.HasPrefix(path, "self::") {
		return basetypes.ModuleLocalProject
	}
	if path == "std" || strings.HasPrefix(path, "std::") || path == "core" || strings.HasPrefix(path, "core::") || path == "alloc" || strings.HasPrefix(path, "alloc::") {
		return basetypes.ModuleStandardLibrary
	}
	return basetypes.ModuleUnknown
}

func (h *RustHandler) emitUse(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, aliases rustAliasMap) {
	def := m.Captures["use.def"]
	if def == nil || def.Node == nil {
		return
	}
	for _, info := range parseRustUses(def.Node.Content(src)) {
		if info.path == "" {
			continue
		}
		info.path, info.source = em.ApplyImportContext(info.path, info.source)
		if info.alias != "" {
			aliases[info.alias] = normalizeRustTypeName(info.path)
		}
		line := def.StartLine + 1
		meta := importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: info.path}, info.source)
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindImport, Name: info.displayName, FilePath: em.FilePath,
			StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
			Meta: meta, StartCol: def.StartCol, EndCol: def.EndCol,
		})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
		toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Alias: info.alias, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: def.Node, Meta: map[string]any{
			basetypes.MetaImportedName: info.importedName,
			basetypes.MetaImportPath:   rustImportModulePath(info.path, info.importedName),
			basetypes.MetaBindingKind:  info.bindingKind,
		}, Classification: basetypes.ImportTargetClassification(info.source), Alias: info.alias})
		localName := info.alias
		if localName == "" {
			localName = info.importedName
		}
		importPath := rustImportModulePath(info.path, info.importedName)
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: info.path, ImportPath: importPath,
			LocalName: localName, ImportedName: info.importedName,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageRust, importPath, info.importedName, info.bindingKind),
			StartLine: line, StartCol: def.StartCol,
			BindingKind: info.bindingKind, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin: basetypes.OriginASTResolved,
		})
		em.Result.AddEdge(edge)
	}
}

func rustImportModulePath(path, importedName string) string {
	suffix := "::" + importedName
	if importedName != "" && strings.HasSuffix(path, suffix) {
		return strings.TrimSuffix(path, suffix)
	}
	return path
}

func (h *RustHandler) emitExternalModule(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	def := m.Captures["mod.def"]
	name := m.Captures["mod.name"]
	if def == nil || def.Node == nil || name == nil || name.Text == "" || def.Node.ChildByFieldName("body") != nil {
		return
	}
	line := def.StartLine + 1
	meta := importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: name.Text}, basetypes.ModuleLocalProject)
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: name.Text, FilePath: em.FilePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
		Meta: meta, StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: name.Text, ImportType: basetypes.ImportTypeModule, IsResolved: true},
		Kind: basetypes.EdgeImports, Line: line, SourceNode: def.Node, Meta: map[string]any{
			basetypes.MetaImportPath: name.Text, basetypes.MetaBindingKind: basetypes.ImportBindingKindNamespace,
		}, Classification: basetypes.ImportTargetClassification(basetypes.ModuleLocalProject),
	}))
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: name.Text, ImportPath: name.Text, LocalName: name.Text,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageRust, name.Text, "", basetypes.ImportBindingKindNamespace),
		StartLine: line, StartCol: def.StartCol, BindingKind: basetypes.ImportBindingKindNamespace,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved,
	})
}
