// Package stdlib provides multi-language standard-library import-path detection.
// It answers the core question: "Does this package path belong to the language's standard library?"
//
// Detection strategy varies by language:
//   - Go: heuristic — the first path segment without a dot indicates stdlib
//   - Python / Rust / JavaScript: language-specific handler functions + table lookup
//   - Other languages: static prefix-table matching
//
// All functions are pure (no side effects) and concurrency-safe.
package stdlib

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// IsStdLib reports whether pkgPath belongs to the standard library of lang.
// Parameter lang is the language name; pkgPath is the import path.
func IsStdLib(lang, pkgPath string) bool {
	if pkgPath == "" {
		return false
	}

	// Languages with a dedicated handler function return immediately without falling through.
	switch lang {
	case basetypes.LanguageGo:
		return isGoStdlib(pkgPath)
	case basetypes.LanguagePython:
		return isPythonStdlib(pkgPath)
	case basetypes.LanguageJavaScript:
		return isNodeCoreModule(pkgPath)
	case basetypes.LanguageRust:
		return isRustStdlib(pkgPath)
	}

	// Remaining languages use prefix-table matching.
	return isStdLibByPrefix(lang, pkgPath)
}

// isStdLibByPrefix checks whether pkgPath matches any prefix in stdlibTable for the given language.
func isStdLibByPrefix(lang, pkgPath string) bool {
	for _, entry := range stdlibTable {
		if entry.Language != lang {
			continue
		}
		for _, prefix := range entry.Prefixes {
			if pkgPath == prefix {
				return true
			}

			if hasSepSuffix(prefix) {
				if strings.HasPrefix(pkgPath, prefix) {
					return true
				}
			} else {
				for _, sep := range stdlibSeparators {
					if strings.HasPrefix(pkgPath, prefix+sep) {
						return true
					}
				}
			}
		}
	}
	return false
}

// isInStdlibTable checks whether name exactly equals any prefix registered for the given language.
func isInStdlibTable(lang, name string) bool {
	for _, entry := range stdlibTable {
		if entry.Language != lang {
			continue
		}
		for _, prefix := range entry.Prefixes {
			if name == prefix {
				return true
			}
		}
	}
	return false
}

// hasSepSuffix reports whether s ends with a namespace separator character.
func hasSepSuffix(s string) bool {
	for _, sep := range stdlibSeparators {
		if strings.HasSuffix(s, sep) {
			return true
		}
	}
	return false
}

// hasDottedPrefix reports whether importPath equals a given root or starts with "root.".
// Provided for external callers that require dotted namespace matching.
func hasDottedPrefix(importPath string, roots ...string) bool {
	for _, r := range roots {
		if importPath == r || strings.HasPrefix(importPath, r+".") {
			return true
		}
	}
	return false
}

// pyTopLevelModule returns the top-level module name from a Python import path.
func pyTopLevelModule(importPath string) string {
	if i := strings.IndexByte(importPath, '.'); i >= 0 {
		return importPath[:i]
	}
	return importPath
}

// rustRootModule returns the root module name from a Rust path.
func rustRootModule(path string) string {
	if i := strings.IndexAny(path, ":/"); i >= 0 {
		return path[:i]
	}
	return path
}

// isNodeCoreModule reports whether spec is a Node.js built-in core module.
// Checks both the JavaScript and TypeScript tables because TypeScript is a superset of JS
// and also resolves to @types/node.
func isNodeCoreModule(spec string) bool {
	s := strings.TrimPrefix(spec, "node:")
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	if isInStdlibTable(basetypes.LanguageJavaScript, s) {
		return true
	}
	return isInStdlibTable(basetypes.LanguageTypeScript, s)
}

// isGoStdlib reports whether path is a Go standard-library package.
func isGoStdlib(path string) bool {
	if path == "" {
		return false
	}
	return isStdLibByPrefix(basetypes.LanguageGo, path)
}

// isRustStdlib reports whether pkgPath is a Rust standard-library crate.
func isRustStdlib(pkgPath string) bool {
	pkgPath = rustRootModule(pkgPath)
	return isInStdlibTable(basetypes.LanguageRust, pkgPath)
}

// isPythonStdlib reports whether pkgPath is a Python standard-library module.
func isPythonStdlib(pkgPath string) bool {
	return isInStdlibTable(basetypes.LanguagePython, pyTopLevelModule(pkgPath))
}
