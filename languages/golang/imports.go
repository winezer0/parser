package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/modelutils/importclassification"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// collectGoImportAliases preloads aliases before query matches emit call edges.
// Query match order is not an import-resolution contract, so calls must not depend
// on the import declaration being visited first.
func collectGoImportAliases(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter, imports map[string]string) {
	if root == nil || em == nil || imports == nil {
		return
	}
	walkAST(root, func(node *sitter.Node) bool {
		if node == nil || node.Type() != "import_spec" {
			return true
		}
		pathNode := node.ChildByFieldName("path")
		if pathNode == nil {
			return true
		}
		importPath, _ := em.ApplyImportContext(strings.Trim(pathNode.Content(src), `"`), basetypes.ModuleUnknown)
		alias := ""
		if aliasNode := node.ChildByFieldName("name"); aliasNode != nil {
			alias = strings.TrimSpace(aliasNode.Content(src))
		}
		if alias == "_" || alias == "." {
			return true
		}
		if alias == "" {
			alias = importPath
			if index := strings.LastIndex(importPath, "/"); index >= 0 {
				alias = importPath[index+1:]
			}
			if configured, ok := em.ImportName(importPath); ok {
				alias = configured
			}
		}
		if alias != "" && importPath != "" {
			imports[alias] = importPath
		}
		return true
	})
}

// emitImport records the imported edges and populates the alias→path mapping
// Used when calling the category selector
func (h *GoHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, imports map[string]string) {
	pathCap := m.Captures["import.path"]
	importPath := strings.Trim(pathCap.Text, `"`)
	line := pathCap.StartLine + 1

	// Mark file whether to use cgo
	for _, n := range em.Result.Nodes {
		if n.ID == em.FileID && importPath == "C" {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaUsesCGO] = true
			break
		}
	}
	importSource := goImportSource(importPath)
	importPath, importSource = em.ApplyImportContext(importPath, importSource)

	rawAlias := ""
	if a, ok := m.Captures["import.alias"]; ok {
		rawAlias = strings.TrimSpace(a.Text)
	}
	displayName := rawAlias
	mapAlias := rawAlias
	switch rawAlias {
	case "_", ".":
		displayName = importPath
		if i := strings.LastIndex(importPath, "/"); i >= 0 {
			displayName = importPath[i+1:]
		}
	case "":
		displayName = importPath
		if i := strings.LastIndex(importPath, "/"); i >= 0 {
			displayName = importPath[i+1:]
		}
		if configuredName, ok := em.ImportName(importPath); ok {
			displayName = configuredName
		}
		mapAlias = displayName
	}
	importedName := displayName
	declaredPackageName := ""
	if configuredName, ok := em.ImportName(importPath); ok {
		importedName = configuredName
		declaredPackageName = configuredName
	}

	importMeta := importclassification.ApplyMeta(map[string]any{
		basetypes.MetaPath: importPath,
	}, importSource)
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: displayName,
		FilePath: em.FilePath, Language: basetypes.LanguageGo, PkgName: em.PkgName,
		StartLine: line, EndLine: line, Meta: importMeta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNodeFromID(node.ID),
		Kind: basetypes.EdgeContains, SourceFile: em.FilePath, Line: line,
	}))
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: "", ImportType: basetypes.ImportTypePackage, Alias: rawAlias, IsResolved: true}
	importToNode.PkgName = importPath
	importEdge := em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: importToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node,
		Meta: map[string]any{
			basetypes.MetaImportPath:     importPath,
			basetypes.MetaImportedName:   importedName,
			basetypes.MetaBindingKind:    basetypes.ImportBindingKindPackage,
			basetypes.MetaBindingSource:  goImportBindingSource(em, importPath),
			basetypes.MetaBindingOrigin:  goImportBindingOrigin(em, importPath),
			basetypes.MetaImportStartCol: pathCap.StartCol,
		}, Classification: basetypes.ImportTargetClassification(importSource), Alias: rawAlias})

	em.Result.AddEdge(importEdge)

	if rawAlias == "_" || rawAlias == "." {
		bindingKind := basetypes.ImportBindingKindSideEffect
		if rawAlias == "." {
			bindingKind = basetypes.ImportBindingKindWildcard
		}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: strings.Trim(pathCap.Text, `"`), ImportPath: importPath,
			ImportedName: importedName, DeclaredPackageName: declaredPackageName,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageGo, importPath, importedName, bindingKind),
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: bindingKind,
			ResolutionSource: goImportBindingSource(em, importPath), Origin: goImportBindingOrigin(em, importPath),
		})
		return
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: strings.Trim(pathCap.Text, `"`), ImportPath: importPath,
		LocalName: mapAlias, ImportedName: "", DeclaredPackageName: declaredPackageName,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageGo, importPath, "", basetypes.ImportBindingKindPackage),
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind:      basetypes.ImportBindingKindPackage,
		ResolutionSource: goImportBindingSource(em, importPath),
		Origin:           goImportBindingOrigin(em, importPath),
	})
	imports[mapAlias] = importPath
}

func goImportBindingSource(em *tsemitter.NodeEmitter, importPath string) string {
	if _, ok := em.ImportName(importPath); ok {
		return basetypes.ImportBindingSourceUserConfig
	}
	return basetypes.ImportBindingSourceParserHeuristic
}

func goImportBindingOrigin(em *tsemitter.NodeEmitter, importPath string) string {
	if _, ok := em.ImportName(importPath); ok {
		return basetypes.OriginASTResolved
	}
	return basetypes.OriginASTInferredFallback
}

func goImportSource(importPath string) basetypes.ModuleClass {
	if stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return basetypes.ModuleStandardLibrary
	}
	if isExternalGoImport(importPath) {
		return basetypes.ModuleDependency
	}
	return basetypes.ModuleUnknown
}

// goWorkflowReceiverAlias ​​returns the local alias of the Temporal workflow package within the file
// Handling explicit aliases (import wf "go.temporal.io/sdk/workflow" → "wf")
// Handling alias-less imports (import "go.temporal.io/sdk/workflow" → "workflow")
// Returns "" when not imported
func goWorkflowReceiverAlias(root *sitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	var found string
	walkAST(root, func(n *sitter.Node) bool {
		if n == nil || found != "" {
			return false
		}
		if n.Type() == "import_spec" {
			pathNode := n.ChildByFieldName("path")
			if pathNode != nil {
				p := pathNode.Content(src)
				if len(p) >= 2 {
					p = p[1 : len(p)-1]
				}
				if p == goWorkflowPkgPath {
					if nameNode := n.ChildByFieldName("name"); nameNode != nil {
						found = nameNode.Content(src)
					} else {
						found = "workflow"
					}
					return false
				}
			}
		}
		return true
	})
	return found
}

// goCanonicalWorkflowReceiver Canonicalizes an aliased workflow receiver
func goCanonicalWorkflowReceiver(receiver, wfAlias string) string {
	if wfAlias != "" && receiver == wfAlias {
		return "workflow"
	}
	return receiver
}
