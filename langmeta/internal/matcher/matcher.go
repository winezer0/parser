// Package matcher provides shared package-path matching primitives for langmeta.
package matcher

import "strings"

// Mode describes how a metadata pattern is matched.
type Mode string

const (
	Exact  Mode = "exact"
	Prefix Mode = "prefix"
	Root   Mode = "root"
)

// Normalization describes language-specific package-path normalization.
type Normalization string

const (
	NormalizeIdentity Normalization = "identity"
	NormalizeTopLevel Normalization = "top_level"
	NormalizeRustRoot Normalization = "rust_root"
	NormalizeNodeCore Normalization = "node_core"
)

const DefaultSeparators = "/:.\\"

// PackageRule is a package-path matching rule shared by stdlib and thirdparty.
type PackageRule struct {
	Pattern string
	Mode    Mode
}

// RuleSet is the complete package matching policy for one language and source.
// Keeping normalization, separators, and rules together prevents callers from
// applying different matching semantics to otherwise identical configurations.
type RuleSet struct {
	Normalization Normalization
	Separators    string
	Rules         []PackageRule
}

// Match applies the configured normalization and package-boundary rules.
func (r RuleSet) Match(packagePath string) bool {
	packagePath = NormalizePackage(packagePath, r.Normalization)
	separators := r.Separators
	if separators == "" {
		separators = DefaultSeparators
	}
	for _, rule := range r.Rules {
		if MatchPackage(rule, packagePath, separators) {
			return true
		}
	}
	return false
}

// MatchPackage applies a package rule using namespace-boundary semantics.
func MatchPackage(rule PackageRule, packagePath, separators string) bool {
	if rule.Pattern == "" || packagePath == "" {
		return false
	}
	switch rule.Mode {
	case Exact:
		return packagePath == rule.Pattern
	case Root:
		return PackageRoot(packagePath, separators) == rule.Pattern
	case Prefix:
		return HasPrefix(packagePath, rule.Pattern, separators)
	default:
		return false
	}
}

// HasPrefix reports whether value equals prefix or continues at a namespace boundary.
func HasPrefix(value, prefix, separators string) bool {
	if value == prefix {
		return true
	}
	if !strings.HasPrefix(value, prefix) || len(value) == len(prefix) {
		return false
	}
	if strings.ContainsRune(separators, rune(prefix[len(prefix)-1])) {
		return true
	}
	return strings.ContainsRune(separators, rune(value[len(prefix)]))
}

// PackageRoot returns the first namespace component of a package path.
func PackageRoot(packagePath, separators string) string {
	if index := strings.IndexAny(packagePath, separators); index >= 0 {
		return packagePath[:index]
	}
	return packagePath
}

// NormalizePackage applies a supported language-specific package normalization.
func NormalizePackage(packagePath string, normalization Normalization) string {
	packagePath = strings.TrimSpace(packagePath)
	switch normalization {
	case NormalizeTopLevel:
		if index := strings.IndexByte(packagePath, '.'); index >= 0 {
			return packagePath[:index]
		}
	case NormalizeRustRoot:
		return PackageRoot(packagePath, ":/")
	case NormalizeNodeCore:
		packagePath = strings.TrimPrefix(packagePath, "node:")
		return PackageRoot(packagePath, "/")
	}
	return packagePath
}
