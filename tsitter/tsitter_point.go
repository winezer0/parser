package tsitter

import ts "github.com/tree-sitter/go-tree-sitter"

// Point is a position struct, fully aligned with the smacker library's point structure.
// Both Row and Column use uint32.
type Point struct {
	Row    uint32
	Column uint32
}

// fromTSPoint converts a ts library point object into the package's unified Point struct.
func fromTSPoint(p ts.Point) Point {
	return Point{Row: uint32(p.Row), Column: uint32(p.Column)}
}
