package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// rustVisibility normalizes public, crate, and private Rust visibility.
func rustVisibility(node *sitter.Node, src []byte) string {
	visibility, _, _ := rustVisibilityFacts(node, src)
	return visibility
}

// rustCallableVisibilityMeta returns normalized visibility and restricted module facts.
func rustCallableVisibilityMeta(node *sitter.Node, src []byte) (map[string]any, []basetypes.AccessBoundaryFact) {
	visibility, scope, root := rustVisibilityFacts(node, src)
	meta := map[string]any{basetypes.MetaVisibility: visibility}
	var boundaries []basetypes.AccessBoundaryFact
	if scope != "" {
		boundaries = []basetypes.AccessBoundaryFact{{Scope: scope, Root: root, Origin: basetypes.AccessBoundaryOriginDeclaration}}
	}
	return meta, boundaries
}

// rustVisibilityFacts normalizes Rust visibility and deferred module boundaries.
func rustVisibilityFacts(node *sitter.Node, src []byte) (string, basetypes.AccessBoundaryScope, string) {
	if node == nil {
		return basetypes.VisibilityPrivate, "", ""
	}
	header := node.Content(src)
	if index := strings.Index(header, "fn"); index >= 0 {
		header = header[:index]
	}
	header = strings.TrimSpace(header)
	if strings.HasPrefix(header, "pub(crate)") {
		return basetypes.VisibilityInternal, basetypes.AccessScopeCrate, ""
	}
	if strings.HasPrefix(header, "pub(super)") {
		return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootParentModule
	}
	if strings.HasPrefix(header, "pub(in ") {
		if end := strings.Index(header, ")"); end > len("pub(in ") {
			module := strings.TrimSpace(header[len("pub(in "):end])
			switch {
			case module == "crate":
				return basetypes.VisibilityInternal, basetypes.AccessScopeCrate, ""
			case strings.HasPrefix(module, "crate::"):
				return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCratePrefix + rustModulePath(strings.TrimPrefix(module, "crate::"))
			case module == "self":
				return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCurrentModule
			case strings.HasPrefix(module, "self::"):
				return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCurrentPrefix + rustModulePath(strings.TrimPrefix(module, "self::"))
			case module == "super":
				return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootParentModule
			case strings.HasPrefix(module, "super::"):
				return basetypes.VisibilityPublic, basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootParentPrefix + rustModulePath(strings.TrimPrefix(module, "super::"))
			}
		}
	}
	if strings.HasPrefix(header, "pub ") || header == "pub" {
		return basetypes.VisibilityPublic, "", ""
	}
	return basetypes.VisibilityPrivate, "", ""
}

// rustModulePath converts a Rust path into a slash-delimited module path.
func rustModulePath(value string) string {
	return strings.ReplaceAll(value, "::", "/")
}
