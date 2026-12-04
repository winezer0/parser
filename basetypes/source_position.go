package basetypes

// SourceLineBase is the first line number exposed by parser and CodeIndex APIs.
const SourceLineBase = 1

// SourceColumnBase is the first public one-based UTF-8 byte column.
const SourceColumnBase = 1

// ParameterIndexBase is the first parameter index exposed by parser and CodeIndex APIs.
const ParameterIndexBase = 1

// UnknownSourceLine is used when a source line is unavailable.
const UnknownSourceLine = 0

// UnknownSourceColumn is used when a source column is unavailable.
const UnknownSourceColumn = 0

// UnknownParameterIndex is used when a parameter index is unavailable.
const UnknownParameterIndex = 0

// SourceLineFromTreeSitterRow converts Tree-sitter's zero-based row to a one-based source line.
func SourceLineFromTreeSitterRow(row uint32) int {
	return int(row) + SourceLineBase
}

// SourceColumnFromTreeSitterColumn converts Tree-sitter's zero-based UTF-8 byte column to a public byte column.
func SourceColumnFromTreeSitterColumn(column uint32) int {
	return int(column) + SourceColumnBase
}

// TreeSitterColumnFromSourceColumn converts a public UTF-8 byte column to Tree-sitter's zero-based byte column.
// It returns -1 for the unknown column value or any invalid column.
func TreeSitterColumnFromSourceColumn(column int) int {
	if column < SourceColumnBase {
		return -1
	}
	return column - SourceColumnBase
}

// ParameterIndexFromZeroBased converts an internal zero-based parameter index to a one-based public index.
// It returns UnknownParameterIndex for an invalid index.
func ParameterIndexFromZeroBased(index int) int {
	if index < 0 {
		return UnknownParameterIndex
	}
	return index + ParameterIndexBase
}

// ZeroBasedParameterIndexFromParameterIndex converts a one-based public parameter index to a zero-based index.
// It returns -1 for the unknown parameter index or any invalid index.
func ZeroBasedParameterIndexFromParameterIndex(index int) int {
	if index < ParameterIndexBase {
		return -1
	}
	return index - ParameterIndexBase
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

// IsKnownSourceColumn reports whether column is a valid public source column.
func IsKnownSourceColumn(column int) bool {
	return column >= SourceColumnBase
}

// IsKnownParameterIndex reports whether index is a valid public parameter index.
func IsKnownParameterIndex(index int) bool {
	return index >= ParameterIndexBase
}

// SourceLineFromZeroBased converts a protocol line to a public line, preserving invalid values as unknown.
func SourceLineFromZeroBased(line int) int {
	if line < 0 {
		return UnknownSourceLine
	}
	return line + SourceLineBase
}

// ZeroBasedLineFromSourceLine converts a public line to a protocol line or -1 when unknown.
func ZeroBasedLineFromSourceLine(line int) int {
	if !IsKnownSourceLine(line) {
		return -1
	}
	return line - SourceLineBase
}

// SourceColumnFromZeroBased converts a zero-based UTF-8 byte column to a public byte column or unknown.
// Protocol offsets in UTF-16 or UTF-32 units must use SourceCoordinateMap instead.
//
// Deprecated: use SourceCoordinateMap when the input comes from a protocol or source offset.
func SourceColumnFromZeroBased(column int) int {
	if column < 0 {
		return UnknownSourceColumn
	}
	return column + SourceColumnBase
}
