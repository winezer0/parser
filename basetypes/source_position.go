package basetypes

// SourceLineBase is the first line number exposed by parser and CodeIndex APIs.
const SourceLineBase = 1

// SourceColumnBase is the first column exposed by parser and CodeIndex APIs.
const SourceColumnBase = 0

// UnknownSourceLine is used when a source line is unavailable.
const UnknownSourceLine = 0

// SourceLineFromTreeSitterRow converts Tree-sitter's zero-based row to a one-based source line.
func SourceLineFromTreeSitterRow(row uint32) int {
	return int(row) + SourceLineBase
}

// TreeSitterRowFromSourceLine converts a one-based source line to a zero-based Tree-sitter row.
// It returns -1 for the unknown line value or any invalid line.
func TreeSitterRowFromSourceLine(line int) int {
	if line < SourceLineBase {
		return -1
	}
	return line - SourceLineBase
}

// IsKnownSourceLine reports whether line is a valid public source line.
func IsKnownSourceLine(line int) bool {
	return line >= SourceLineBase
}
