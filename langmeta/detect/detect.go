// Package detect 提供基于文件内容和路径的编程语言检测功能。
//
// 该包封装了语言识别的核心逻辑，包括：
//   - 静态扩展名→语言名映射
//   - Shebang 解释器行解析
//   - 歧义后缀内容探测（.h, .m, .xml 等）
//   - 特定语言标记检测（Objective-C, C++, MATLAB 等）
//
// 设计目标：
//   - 独立于 parser 核心包，避免循环依赖
//   - 提供纯函数接口，无状态、可并发安全调用
//   - 支持增量扩展新的语言检测规则
//
// 统一入口：
//   - DetectFile(filePath, content) — 综合路径与内容判断语言，完整替代各调用方的同类函数
package detect

import (
	"bytes"
	"path"
	"path/filepath"
	"strings"
)

// sniffPrefixCap 内容嗅探读取字节上限
// 语言识别大多仅依靠文件开头少量内容，设置读取上限可避免扫描大文件全文，保证识别效率
const sniffPrefixCap = 64 * 1024

// extToLang 文件扩展名（带小数点）到语言名的静态映射。
// 用于无内容场景下的快速路径检测（如 contracts3 中 Extract 流程的预过滤）。
var extToLang = map[string]string{
	".go":      "go",
	".ts":      "typescript",
	".tsx":     "typescript",
	".mts":     "typescript",
	".cts":     "typescript",
	".js":      "javascript",
	".jsx":     "javascript",
	".mjs":     "javascript",
	".cjs":     "javascript",
	".py":      "python",
	".pyw":     "python",
	".java":    "java",
	".kt":      "kotlin",
	".kts":     "kotlin",
	".ktm":     "kotlin",
	".rs":      "rust",
	".rb":      "ruby",
	".rbw":     "ruby",
	".php":     "php",
	".phtml":   "php",
	".php3":    "php",
	".php4":    "php",
	".php5":    "php",
	".php7":    "php",
	".phps":    "php",
	".cs":      "csharp",
	".c":       "c",
	".h":       "c",
	".cpp":     "cpp",
	".cc":      "cpp",
	".cxx":     "cpp",
	".c++":     "cpp",
	".hpp":     "cpp",
	".hh":      "cpp",
	".hxx":     "cpp",
	".dart":    "dart",
	".scala":   "scala",
	".sc":      "scala",
	".groovy":  "groovy",
	".gvy":     "groovy",
	".gy":      "groovy",
	".gsh":     "groovy",
	".swift":   "swift",
	".zig":     "zig",
	".m":       "objc",
	".xml":     "xml",
	".graphql": "graphql",
	".thrift":  "thrift",
	".proto":   "protobuf",
	".yaml":    "yaml",
	".yml":     "yaml",
	".mod":     "go",
	".svelte":  "typescript",
}

// exactFileNames 完整文件名（非扩展名）到语言名的映射。
var exactFileNames = map[string]string{
	"Makefile":                "make",
	"Dockerfile":              "dockerfile",
	"CMakeLists.txt":          "cm",
	"setup.py":                "python",
	"go.mod":                  "go",
	"go.sum":                  "go",
	"Cargo.toml":              "rust",
	"package.json":            "javascript",
	"pyproject.toml":          "python",
	"Gemfile":                 "ruby",
	"mix.exs":                 "elixir",
	"Directory.Build.props":   "csharp",
	"Directory.Build.targets": "csharp",
	"packages.config":         "csharp",
	"pom.xml":                 "java",
	"build.gradle":            "java",
	"build.gradle.kts":        "kotlin",
}

// DetectFile 综合文件路径与内容判断编程语言，是本包的统一高层入口。
//
// 检测优先级：
//  1. 完整精确文件名匹配（如 "Makefile"、"Dockerfile"）
//  2. 复合后缀（如 .blade.php、.html.erb），先于单一后缀尝试
//  3. 单一文件后缀静态映射（如 .go、.py）；对 .h、.m 三类歧义后缀额外做内容探测
//  4. 文件首行 #! 解释器行（如 #!/usr/bin/env python3）
//
// 参数 filePath 为文件路径；content 为文件内容字节（允许 nil）。
// 返回 (语言名, true) 或 ("", false)。
//
// 注意：DetectFile 使用包内置静态映射（独立于 tsmgr.Registry），
// 仅检测文件名/扩展名特征与内容特征，不查询外部已注册提取器表。
func DetectFile(filePath string, content []byte) (string, bool) {
	base := filepath.Base(filePath)
	// 1. 精确匹配完整文件名
	if lang, ok := exactFileNames[base]; ok {
		return lang, true
	}
	// 2. 复合后缀
	if idx := strings.LastIndex(base, "."); idx > 0 {
		if prev := strings.LastIndex(base[:idx], "."); prev >= 0 {
			if lang, ok := extToLang[base[prev:]]; ok {
				return lang, true
			}
		}
	}
	// 3. 单一后缀静态映射
	ext := filepath.Ext(filePath)
	if lang, ok := extToLang[ext]; ok {
		if refined, refok := DetectAmbiguousExt(ext, content); refok {
			return refined, true
		}
		return lang, true
	}
	if ext != "" {
		if refined, refok := DetectAmbiguousExt(ext, content); refok {
			return refined, true
		}
	}
	// 4. 后缀无法识别时，解析 #! 解释器行
	if lang, ok := DetectShebang(content); ok {
		return lang, true
	}
	return "", false
}

// shebangInterpreters 解释器名与编程语言映射表
// 将脚本文件头部 #! 指令里的解释器名称，映射为对应解析器所属语言标识。
var shebangInterpreters = map[string]string{
	"sh":         "bash",
	"bash":       "bash",
	"zsh":        "bash",
	"ksh":        "bash",
	"dash":       "bash",
	"ash":        "bash",
	"python":     "python",
	"python2":    "python",
	"python3":    "python",
	"perl":       "perl",
	"ruby":       "ruby",
	"node":       "javascript",
	"nodejs":     "javascript",
	"deno":       "typescript",
	"bun":        "typescript",
	"php":        "php",
	"lua":        "lua",
	"tclsh":      "tcl",
	"wish":       "tcl",
	"pwsh":       "powershell",
	"powershell": "powershell",
	"groovy":     "groovy",
	"elixir":     "elixir",
	"julia":      "julia",
	"rscript":    "r",
}

// DetectShebang 解析文件头部 #! 脚本解释器行，根据解释器名称匹配对应编程语言
//
// 支持多种常见写法：
//  1. 直接指定解释器路径（如 #!/bin/bash）
//  2. 通过 env 间接调用（如 #!/usr/bin/env python3），兼容 env -S、环境变量赋值等参数格式
//  3. 识别带版本号的解释器名称（如 python3.11）
//
// 无解释器行、无法识别解释器时，返回空字符串与 false
func DetectShebang(content []byte) (string, bool) {
	b := bytes.TrimPrefix(content, []byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM
	if len(b) < 2 || b[0] != '#' || b[1] != '!' {
		return "", false
	}
	line := b[2:]
	if nl := bytes.IndexByte(line, '\n'); nl >= 0 {
		line = line[:nl]
	}
	fields := strings.Fields(string(line))
	if len(fields) == 0 {
		return "", false
	}
	interp := strings.ToLower(path.Base(fields[0]))
	if interp == "env" {
		// `#!/usr/bin/env [-S] [VAR=val] interp` — the real
		// interpreter is the first token that is neither an env flag
		// nor a NAME=VALUE assignment.
		interp = ""
		for _, f := range fields[1:] {
			if strings.HasPrefix(f, "-") || strings.Contains(f, "=") {
				continue
			}
			interp = strings.ToLower(path.Base(f))
			break
		}
		if interp == "" {
			return "", false
		}
	}

	// 优先精准匹配解释器名
	if lang, ok := shebangInterpreters[interp]; ok {
		return lang, true
	}

	// 去除版本后缀后再次匹配（兼容 python3.11、perl5 这类带版本的名称）
	if lang, ok := shebangInterpreters[trimInterpVersion(interp)]; ok {
		return lang, true
	}
	return "", false
}

// DetectAmbiguousExt 对存在歧义的文件后缀做内容探测，精准区分具体语言
//
// 参数 ext 为带小数点的文件后缀；
// 探测成功并确定具体语言则返回（语言名，true）；
// 后缀无歧义、内容无法判定时返回（空字符串，false），调用方应沿用后缀默认映射语言
//
// 当前支持的歧义后缀：
//   - .h  → C / C++ / Objective-C header
//   - .m  → Objective-C / MATLAB / Mathematica source
//   - .xml → MyBatis mapper / Spring beans XML
func DetectAmbiguousExt(ext string, content []byte) (string, bool) {
	if len(content) == 0 {
		return "", false
	}
	probe := content
	if len(probe) > sniffPrefixCap {
		probe = probe[:sniffPrefixCap]
	}
	switch strings.ToLower(ext) {
	case ".h":
		// C / C++ / Objective-C header.
		if hasObjCMarkers(probe) {
			return "objc", true
		}
		if hasCppMarkers(probe) {
			return "cpp", true
		}
	case ".m":
		// Objective-C / MATLAB / Mathematica source.
		if hasObjCMarkers(probe) {
			return "objc", true
		}
		if hasMatlabMarkers(probe) {
			return "matlab", true
		}
		if hasMathematicaMarkers(probe) {
			return "mathematica", true
		}
	case ".xml":
		// A MyBatis mapper / Spring beans XML routes to its specific
		// extractor; every other .xml keeps the generic "xml" default.
		if hasMyBatisMapperMarkers(probe) {
			return "mybatis", true
		}
		if hasSpringBeansMarkers(probe) {
			return "spring", true
		}
	}
	return "", false
}

// hasMyBatisMapperMarkers 判断当前 XML 内容是否为 MyBatis 映射文件
// 判定依据：包含 <mapper 根标签，或声明了 MyBatis Mapper 对应的 DTD 文档类型定义
func hasMyBatisMapperMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("<mapper")) || bytes.Contains(b, []byte("mybatis.org//DTD Mapper"))
}

// hasSpringBeansMarkers 判断内容是否为 Spring 容器配置 XML 文件
// 识别依据：包含 Spring Beans 命名空间地址，或是同时存在 <beans>、<bean> 标签
func hasSpringBeansMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("springframework.org/schema/beans")) ||
		(bytes.Contains(b, []byte("<beans")) && bytes.Contains(b, []byte("<bean")))
}

// hasObjCMarkers 检测内容中是否包含 Objective-C 专属语法标识
func hasObjCMarkers(b []byte) bool {
	for _, m := range []string{
		"@interface", "@implementation", "@protocol", "@property", "#import ",
	} {
		if bytes.Contains(b, []byte(m)) {
			return true
		}
	}
	return false
}

// hasCppMarkers 检测内容中是否包含 C++ 独有语法，用于区分 .h 头文件是 C 还是 C++
func hasCppMarkers(b []byte) bool {
	for _, m := range []string{
		"::", "namespace ", "template<", "template <",
		"public:", "private:", "protected:", "virtual ",
		"nullptr", "constexpr",
	} {
		if bytes.Contains(b, []byte(m)) {
			return true
		}
	}
	return false
}

// hasMatlabMarkers 检测内容是否为 MATLAB 代码
// 判定依据：包含 classdef 类定义，或以 function 开头的函数定义行
func hasMatlabMarkers(b []byte) bool {
	if bytes.Contains(b, []byte("classdef ")) {
		return true
	}
	for _, line := range bytes.Split(b, []byte("\n")) {
		t := bytes.TrimLeft(line, " \t")
		if bytes.HasPrefix(t, []byte("function ")) || bytes.HasPrefix(t, []byte("function[")) {
			return true
		}
	}
	return false
}

// hasMathematicaMarkers 检测内容是否为 Mathematica（Wolfram 语言）代码/包文件
// 采用保守匹配规则：识别 BeginPackage[ 指令或 (* :: 格式的单元格标记
// 可避免误判 C 语言里 (*ptr) 这类指针写法
func hasMathematicaMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("BeginPackage[")) ||
		bytes.Contains(b, []byte("(* ::")) ||
		bytes.Contains(b, []byte("(*::"))
}

// trimInterpVersion 剔除解释器名称末尾的版本号后缀
// 示例：python3.11 → python、ruby2 → ruby
func trimInterpVersion(interp string) string {
	end := len(interp)
	for end > 0 {
		c := interp[end-1]
		if (c >= '0' && c <= '9') || c == '.' {
			end--
			continue
		}
		break
	}
	return interp[:end]
}
