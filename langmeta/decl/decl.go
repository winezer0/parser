// Package decl 提供语言无关的代码模式检测工具。
//
// 与 builtin 和 stdlib 不同，该包不包含标准库领域知识，
// 而是提供跨语言通用的启发式检测能力（声明行识别、项目配置文件列表）。
package decl

import "strings"

// IsTypeDeclLine 判断单行文本是否以已知声明关键字开头。
// 先对所有语言的声明前缀表做前缀匹配，未命中时回退到裸函数签名启发式。
//
// 该函数不感知语言上下文，同时检查所有语言的关键字。
// 若调用方已知语言，使用对应语言前缀表会更精确。
// 参数 line 为单行文本，返回 true 表示该行是声明。
func IsTypeDeclLine(line string) bool {
	for _, p := range allDeclPrefixes {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return isBareSignature(line)
}

// isBareSignature 回退启发式：包含 '(' 但不含 '=' 或 ';' 的行
// 大概率是函数签名或声明。显式排除 if、for、switch、return、while 等
// 控制流关键字。
func isBareSignature(line string) bool {
	if !strings.Contains(line, "(") {
		return false
	}
	if strings.Contains(line, "=") || strings.Contains(line, ";") {
		return false
	}
	// 排除含 '(' 但不是声明的控制流关键字。
	for _, kw := range nonDeclKeywords {
		if strings.HasPrefix(line, kw) {
			return false
		}
	}
	return true
}
