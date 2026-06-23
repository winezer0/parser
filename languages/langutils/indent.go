package langutils

import "strings"

// FindIndentedBlockEnd 查找缩进块的结束行
func FindIndentedBlockEnd(lines []string, startLine int) int {
	if startLine < 1 || startLine > len(lines) {
		return startLine
	}
	baseIndent := leadingIndent(lines[startLine-1])
	for i := startLine; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		if leadingIndent(line) <= baseIndent {
			return i
		}
	}
	return len(lines)
}

// leadingIndent 返回行首的缩进空格数
func leadingIndent(s string) int {
	count := 0
	for _, ch := range s {
		if ch == ' ' || ch == '\t' {
			count++
		} else {
			break
		}
	}
	return count
}

// FindKeywordBlockEnd 查找以关键字开头的块的结束行
func FindKeywordBlockEnd(lines []string, startLine int, endKeywords ...string) int {
	if startLine < 1 || startLine > len(lines) {
		return startLine
	}
	depth := 0
	for i := startLine - 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		for _, ch := range line {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
				if depth <= 0 {
					return i + 1
				}
			}
		}
		for _, kw := range endKeywords {
			if hasPrefixWord(line, kw) && depth <= 0 {
				return i + 1
			}
		}
	}
	return startLine
}

func hasPrefixWord(s, kw string) bool {
	if !strings.HasPrefix(s, kw) {
		return false
	}
	if len(s) == len(kw) {
		return true
	}
	next := s[len(kw)]
	return next == ' ' || next == '\t' || next == '(' || next == '{'
}
