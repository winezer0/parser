package langutils

// LineAt returns the 1-based line number at byte offset pos
func LineAt(src []byte, pos int) int {
	line := 1
	for i := 0; i < pos && i < len(src); i++ {
		if src[i] == '\n' {
			line++
		}
	}
	return line
}

// ColumnAt returns the zero-based byte column at byte offset pos.
func ColumnAt(src []byte, pos int) int {
	if pos > len(src) {
		pos = len(src)
	}
	if pos < 0 {
		return 0
	}
	column := 0
	for i := pos - 1; i >= 0 && src[i] != '\n'; i-- {
		column++
	}
	return column
}

// FindBlockEnd Finds the approximate end line of a brace-delimited block starting with startLine
func FindBlockEnd(lines []string, startLine int) int {
	depth := 0
	for i := startLine - 1; i < len(lines); i++ {
		for _, ch := range lines[i] {
			switch ch {
			case '{':
				depth++
			case '}':
				depth--
				if depth <= 0 {
					return i + 1
				}
			}
		}
	}
	return startLine
}
