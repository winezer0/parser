// Package detectlang 提供基于文件内容的编程语言检测功能
//
// 该包封装了语言识别的核心逻辑，包括：
//   - Shebang 解释器行解析
//   - 歧义后缀内容探测（.h, .m, .xml 等）
//   - 特定语言标记检测（Objective-C, C++, MATLAB 等）
//
// 设计目标：
//   - 独立于 parser 核心包，避免循环依赖
//   - 提供纯函数接口，无状态、可并发安全调用
//   - 支持增量扩展新的语言检测规则
package detectlang

import (
	"bytes"
	"path"
	"strings"
)

// sniffPrefixCap 内容嗅探读取字节上限
// 语言识别大多仅依靠文件开头少量内容，设置读取上限可避免扫描大文件全文，保证识别效率
const sniffPrefixCap = 64 * 1024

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
