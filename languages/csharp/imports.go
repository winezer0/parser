package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type csharpAliasMap map[string]string

type csharpUsingInfo struct {
	path         string
	displayName  string
	importedName string
	alias        string
	isExternal   bool
	source       basetypes.ModuleClass
}

func parseCSharpUsing(nodeText string) csharpUsingInfo {
	text := strings.TrimSpace(strings.TrimSuffix(nodeText, ";"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "global"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "using"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "static"))
	if text == "" {
		return csharpUsingInfo{}
	}
	info := csharpUsingInfo{source: basetypes.ModuleUnknown}
	if idx := strings.Index(text, "="); idx >= 0 {
		info.alias = strings.TrimSpace(text[:idx])
		info.path = strings.TrimSpace(text[idx+1:])
	} else {
		info.path = text
	}
	if info.path == "" {
		return csharpUsingInfo{}
	}
	info.importedName = csharpImportLeafName(info.path)
	info.displayName = info.importedName
	if info.alias != "" {
		info.displayName = info.alias
	}
	if info.path == "System" || strings.HasPrefix(info.path, "System.") || info.path == "Microsoft" || strings.HasPrefix(info.path, "Microsoft.") {
		info.source = basetypes.ModuleStandardLibrary
	}
	info.isExternal = basetypes.IsExternalModuleClass(info.source)
	return info
}

func csharpImportLeafName(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if idx := strings.LastIndex(path, "."); idx >= 0 {
		return strings.TrimSpace(path[idx+1:])
	}
	return path
}

func resolveCSharpTypeReference(raw string, aliases csharpAliasMap) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	if aliases != nil {
		if resolved := aliases[name]; resolved != "" {
			return resolved
		}
		if idx := strings.Index(name, "<"); idx >= 0 {
			base := strings.TrimSpace(name[:idx])
			if resolved := aliases[base]; resolved != "" {
				return resolved
			}
		}
	}
	return normalizeCSharpTypeName(name)
}

func csharpAliasesVisibleAt(site *sitter.Node, src []byte) csharpAliasMap {
	aliases := make(csharpAliasMap)
	if site == nil {
		return aliases
	}
	root := site
	for root.Parent() != nil {
		root = root.Parent()
	}
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "using_directive" {
			scope := csharpUsingNamespaceScope(node)
			if scope == nil || csharpNodeContains(scope, site) {
				info := parseCSharpUsing(node.Content(src))
				if info.alias != "" && info.path != "" {
					aliases[info.alias] = resolveCSharpTypeReference(info.path, nil)
				}
			}
			return
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			walk(node.NamedChild(index))
		}
	}
	walk(root)
	return aliases
}

func csharpUsingNamespaceScope(node *sitter.Node) *sitter.Node {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "namespace_declaration", "file_scoped_namespace_declaration":
			return parent
		}
	}
	return nil
}

func csharpNodeContains(parent, child *sitter.Node) bool {
	for current := child; current != nil; current = current.Parent() {
		if current.Equal(parent) {
			return true
		}
	}
	return false
}

func csharpAliasDeclaredInFile(root *sitter.Node, name string, src []byte) bool {
	if root == nil || name == "" {
		return false
	}
	if root.Parent() != nil {
		for root.Parent() != nil {
			root = root.Parent()
		}
	}
	var walk func(*sitter.Node) bool
	walk = func(node *sitter.Node) bool {
		if node == nil {
			return false
		}
		if node.Type() == "using_directive" {
			return parseCSharpUsing(node.Content(src)).alias == name
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			if walk(node.NamedChild(index)) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

func csharpStampImportAliasEvidence(meta map[string]any, site *sitter.Node, name, resolvedType string, src []byte) {
	if meta == nil || site == nil || !csharpAliasDeclaredInFile(site, name, src) {
		return
	}
	visibleType := csharpAliasesVisibleAt(site, src)[name]
	if !csharpLocalNameVisibleAt(site, name, src) && visibleType != "" && visibleType == resolvedType {
		meta[basetypes.MetaImportLocalName] = name
		return
	}
	meta[basetypes.MetaImportLocalName] = ""
}

func csharpLocalNameVisibleAt(site *sitter.Node, name string, src []byte) bool {
	callable := csharpEnclosingCallable(site)
	if callable == nil {
		return false
	}
	for _, parameter := range csharpParameterNodes(callable) {
		if declared := parameter.ChildByFieldName("name"); declared != nil && strings.TrimSpace(declared.Content(src)) == name {
			return true
		}
	}
	var walk func(*sitter.Node) bool
	walk = func(node *sitter.Node) bool {
		if node == nil || node.StartByte() >= site.StartByte() {
			return false
		}
		if !node.Equal(callable) && csharpIsCallableNode(node) {
			return false
		}
		if node.Type() == "local_declaration_statement" && node.EndByte() <= site.StartByte() && csharpLocalDeclarationVisible(node, callable, site) {
			var declaration *sitter.Node
			for index := 0; index < int(node.NamedChildCount()); index++ {
				child := node.NamedChild(index)
				if child != nil && child.Type() == "variable_declaration" {
					declaration = child
					break
				}
			}
			if declaration != nil {
				for index := 0; index < int(declaration.NamedChildCount()); index++ {
					variable := declaration.NamedChild(index)
					if variable == nil || variable.Type() != "variable_declarator" {
						continue
					}
					if declared := variable.ChildByFieldName("name"); declared != nil && strings.TrimSpace(declared.Content(src)) == name {
						return true
					}
				}
			}
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			if walk(node.NamedChild(index)) {
				return true
			}
		}
		return false
	}
	return walk(callable)
}

func csharpLocalDeclarationVisible(declaration, callable, site *sitter.Node) bool {
	for scope := declaration.Parent(); scope != nil && !scope.Equal(callable); scope = scope.Parent() {
		if scope.Type() == "block" {
			return csharpNodeContains(scope, site)
		}
	}
	return false
}
