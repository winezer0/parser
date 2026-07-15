// Package stdlib 提供多语言标准库导入路径检测。
// 回答核心问题：「某个包路径是否属于该语言的标准库？」
//
// 检测策略因语言而异：
//   - Go：启发式 — 第一个路径段不含点号即为标准库
//   - Python / Rust / JavaScript：语言专属处理函数 + 查表
//   - 其他语言：静态前缀表匹配
//
// 所有函数均为纯函数（无副作用），并发安全。
package stdlib

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// IsStdLib 判断 pkgPath 是否属于 lang 的标准库。
// 参数 lang 为语言名，pkgPath 为导入路径。
func IsStdLib(lang, pkgPath string) bool {
	if pkgPath == "" {
		return false
	}

	// 有专属处理函数的语言直接返回，不再穿透。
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

	// 其余语言走前缀表匹配。
	return isStdLibByPrefix(lang, pkgPath)
}

// isStdLibByPrefix 检查 pkgPath 是否匹配 stdlibTable 中某项前缀。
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

// isInStdlibTable 检查 name 是否精确等于 lang 的某个前缀。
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

// hasSepSuffix 判断 s 是否以命名空间分隔符结尾。
func hasSepSuffix(s string) bool {
	for _, sep := range stdlibSeparators {
		if strings.HasSuffix(s, sep) {
			return true
		}
	}
	return false
}

// hasDottedPrefix 判断 importPath 是否等于某个根或以「根.」开头。
// 供需要点号命名空间匹配的外部调用方使用。
func hasDottedPrefix(importPath string, roots ...string) bool {
	for _, r := range roots {
		if importPath == r || strings.HasPrefix(importPath, r+".") {
			return true
		}
	}
	return false
}

// pyTopLevelModule 返回 Python 导入路径的顶层模块名。
func pyTopLevelModule(importPath string) string {
	if i := strings.IndexByte(importPath, '.'); i >= 0 {
		return importPath[:i]
	}
	return importPath
}

// rustRootModule 返回 Rust 路径的根模块名。
func rustRootModule(path string) string {
	if i := strings.IndexAny(path, ":/"); i >= 0 {
		return path[:i]
	}
	return path
}

// isNodeCoreModule 判断 spec 是否为 Node.js 内置核心模块。
// 同时检查 JavaScript 和 TypeScript 表，因为 TypeScript 是 JS 的超集且也解析到 @types/node。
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

// isGoStdlib 判断 path 是否为 Go 标准库包。
func isGoStdlib(path string) bool {
	if path == "" {
		return false
	}
	firstSlash := strings.IndexByte(path, '/')
	var firstSegment string
	if firstSlash < 0 {
		firstSegment = path
	} else {
		firstSegment = path[:firstSlash]
	}
	return strings.IndexByte(firstSegment, '.') < 0
}

// isRustStdlib 判断 pkgPath 是否为 Rust 标准库 crate。
func isRustStdlib(pkgPath string) bool {
	pkgPath = rustRootModule(pkgPath)
	return isInStdlibTable(basetypes.LanguageRust, pkgPath)
}

// isPythonStdlib 判断 pkgPath 是否为 Python 标准库模块。
func isPythonStdlib(pkgPath string) bool {
	return isInStdlibTable(basetypes.LanguagePython, pyTopLevelModule(pkgPath))
}
