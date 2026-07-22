package langutils

import "strings"

// FindIndentedBlockEnd Finds the end line of an indented block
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

// leadingIndent returns the number of indent spaces at the beginning of the line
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

// FindKeywordBlockEnd Finds the end line of a block starting with a keyword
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
