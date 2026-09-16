// Package stdlibglobal owns the private index for visibility-sensitive standard-library globals.
package stdlibglobal

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// Visibility identifies the evidence required before a global is available.
type Visibility string

const (
	VisibilityGlobal    Visibility = "global"
	VisibilityPrelude   Visibility = "prelude"
	VisibilityImported  Visibility = "imported"
	VisibilityQualified Visibility = "qualified"
	VisibilityRuntime   Visibility = "runtime"
)

// Global describes a platform-provided symbol with an optional source qualifier.
type Global struct {
	Language      string
	PackagePath   string
	Qualifier     string
	Name          string
	Kind          basetypes.NodeKind
	Visibility    Visibility
	CanonicalName string
	Environment   basetypes.RuntimeEnvironment
}

var (
	byIdentity      = map[string]Global{}
	byQualifiedName = map[string]Global{}
	byName          = map[string][]Global{}
)

// Build replaces the private global indexes from validated catalog entries.
func Build(globals []Global) {
	byIdentity = map[string]Global{}
	byQualifiedName = map[string]Global{}
	byName = map[string][]Global{}
	for _, global := range globals {
		global.Qualifier = CanonicalPackagePath(global.Language, global.Qualifier)
		global.PackagePath = CanonicalPackagePath(global.Language, global.PackagePath)
		identityPackage := global.PackagePath
		if global.Qualifier != "" {
			identityPackage = global.Qualifier
		}
		global.CanonicalName = canonicalName(global.Language, identityPackage, global.Name)
		identityKey := key(global.Language, global.Qualifier, global.Name, string(global.Kind))
		if _, exists := byIdentity[identityKey]; exists {
			panic("duplicate standard-library global metadata")
		}
		byIdentity[identityKey] = global
		qualifiedKey := key(global.Language, identityPackage, global.Name)
		if _, exists := byQualifiedName[qualifiedKey]; exists {
			panic("ambiguous standard-library global metadata")
		}
		byQualifiedName[qualifiedKey] = global
		nameKey := key(global.Language, global.Name, string(global.Kind))
		byName[nameKey] = append(byName[nameKey], global)
	}
	for nameKey := range byName {
		sort.Slice(byName[nameKey], func(i, j int) bool {
			return byName[nameKey][i].CanonicalName < byName[nameKey][j].CanonicalName
		})
	}
}

// Lookup returns an exact package-qualified standard-library global.
func Lookup(language, packagePath, name string) (Global, bool) {
	packagePath = CanonicalPackagePath(language, packagePath)
	global, ok := byQualifiedName[key(language, packagePath, name)]
	return global, ok
}

// Candidates returns deterministic metadata candidates for the unified resolver.
func Candidates(language, name string, kind basetypes.NodeKind) []Global {
	return append([]Global(nil), byName[key(language, name, string(kind))]...)
}

// Snapshot returns a copy used by the catalog freshness fingerprint.
func Snapshot() map[string]Global {
	result := make(map[string]Global, len(byIdentity))
	for identity, global := range byIdentity {
		result[identity] = global
	}
	return result
}

// CanonicalPackagePath returns the catalog-normalized package identity.
func CanonicalPackagePath(language, packagePath string) string {
	if (language == basetypes.LanguageJavaScript || language == basetypes.LanguageTypeScript) && strings.HasPrefix(packagePath, "node:") {
		return strings.TrimPrefix(packagePath, "node:")
	}
	return packagePath
}

func canonicalName(language, packagePath, name string) string {
	if packagePath == "" || name == "" {
		return name
	}
	if strings.HasPrefix(name, packagePath+".") || strings.HasPrefix(name, packagePath+"::") {
		return name
	}
	if language == basetypes.LanguageCpp || language == basetypes.LanguageRust {
		return packagePath + "::" + name
	}
	return packagePath + "." + name
}

func key(parts ...string) string { return strings.Join(parts, "\x00") + "\x00" }
