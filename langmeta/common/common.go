// Package common classifies frequently used third-party packages.
package common

import "strings"

// MatchMode controls how a package rule compares an import path.
type MatchMode string

const (
	MatchExact  MatchMode = "exact"
	MatchPrefix MatchMode = "prefix"
	MatchRoot   MatchMode = "root"
)

// PackageRule identifies a common third-party package for one language.
type PackageRule struct {
	Language string
	Package  string
	Mode     MatchMode
}

var packageRules []PackageRule

// Register adds immutable common-package rules during package initialization.
func Register(rules ...PackageRule) {
	packageRules = append(packageRules, rules...)
}

// IsCommon reports whether packagePath is a known common third-party package.
func IsCommon(language, packagePath string) bool {
	language = strings.TrimSpace(language)
	packagePath = strings.TrimSpace(packagePath)
	if language == "" || packagePath == "" {
		return false
	}
	for _, rule := range packageRules {
		if rule.Language == language && matches(rule, packagePath) {
			return true
		}
	}
	return false
}

func matches(rule PackageRule, packagePath string) bool {
	switch rule.Mode {
	case MatchPrefix:
		return packagePath == rule.Package || hasPackageSuffix(packagePath, rule.Package)
	case MatchRoot:
		return packageRoot(packagePath) == rule.Package
	default:
		return packagePath == rule.Package
	}
}

func hasPackageSuffix(packagePath, root string) bool {
	if !strings.HasPrefix(packagePath, root) || len(packagePath) == len(root) {
		return false
	}
	return strings.ContainsRune("/\\:.", rune(packagePath[len(root)]))
}

func packageRoot(packagePath string) string {
	if index := strings.IndexAny(packagePath, "/\\:"); index >= 0 {
		return packagePath[:index]
	}
	return packagePath
}
