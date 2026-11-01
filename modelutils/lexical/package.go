package lexical

import (
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// PackageKey identifies the language-owned package declaration environment.
type PackageKey struct{ Scope, Directory, Name, Language string }

// PackageIdentity preserves Go directories and Kotlin package-wide declaration scopes.
func PackageIdentity(scope, file, name, language string) PackageKey {
	directory := path.Dir(packageFilePath(file))
	if language == basetypes.LanguageKotlin {
		directory = ""
	}
	return PackageKey{scope, directory, name, language}
}

// Package aggregates parser-proven file declarations without performing import resolution.
type Package struct {
	incomplete   bool
	bindings     map[string]basetypes.LexicalBindingFact
	declarations map[string]map[string][]basetypes.LexicalPosition
}

// NewPackage creates one package environment shared by resolver and query projections.
func NewPackage() *Package {
	return &Package{bindings: make(map[string]basetypes.LexicalBindingFact), declarations: make(map[string]map[string][]basetypes.LexicalPosition)}
}

// AddFile merges declaration slots, retaining conflicting kinds and incomplete inventories.
func (pkg *Package) AddFile(file string, index *Index) {
	if index == nil {
		pkg.incomplete = true
		return
	}
	bindings, complete := index.FileBindings()
	pkg.incomplete = pkg.incomplete || !complete
	for _, binding := range bindings {
		if binding.Kind == basetypes.LexicalImport {
			continue
		}
		if previous, exists := pkg.bindings[binding.Name]; exists && previous.Kind != binding.Kind {
			binding.Kind = basetypes.LexicalUnknown
		}
		pkg.bindings[binding.Name] = binding
		if pkg.declarations[binding.Name] == nil {
			pkg.declarations[binding.Name] = make(map[string][]basetypes.LexicalPosition)
		}
		positions := append([]basetypes.LexicalPosition{binding.Declaration}, binding.AdditionalDeclarations...)
		file = packageFilePath(file)
		pkg.declarations[binding.Name][file] = append(pkg.declarations[binding.Name][file], positions...)
	}
}

// Lookup applies package fallback only after the local lexical environment permits it.
func (pkg *Package) Lookup(name, language string, local basetypes.LexicalLookup) basetypes.LexicalLookup {
	fallback := local.State == basetypes.LexicalAbsent || language == basetypes.LanguageKotlin && local.BoundaryKind == basetypes.LexicalFile
	if !fallback || language != basetypes.LanguageGo && language != basetypes.LanguageKotlin {
		return local
	}
	if pkg == nil || pkg.incomplete {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	binding, exists := pkg.bindings[name]
	if !exists {
		return local
	}
	if binding.Kind == basetypes.LexicalUnknown {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown, Binding: binding}
	}
	if language == basetypes.LanguageKotlin && binding.Kind != basetypes.LexicalFunction && binding.Kind != basetypes.LexicalType {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown, Binding: binding, Deferred: true}
	}
	return basetypes.LexicalLookup{State: basetypes.LexicalBound, Binding: binding}
}

// Declarations returns package source identities without exposing mutable internal maps.
func (pkg *Package) Declarations(name, file string) []basetypes.LexicalPosition {
	if pkg == nil {
		return nil
	}
	return append([]basetypes.LexicalPosition(nil), pkg.declarations[name][packageFilePath(file)]...)
}

// packageFilePath canonicalizes logical graph paths consistently across platforms.
func packageFilePath(file string) string {
	return strings.TrimSpace(strings.ReplaceAll(file, "\\", "/"))
}
