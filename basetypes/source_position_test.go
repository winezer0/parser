package basetypes

import "testing"

func TestSourcePositionConvention(t *testing.T) {
	tests := []struct {
		name string
		row  uint32
		line int
	}{
		{name: "first row", row: 0, line: 1},
		{name: "later row", row: 9, line: 10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SourceLineFromTreeSitterRow(test.row); got != test.line {
				t.Fatalf("source line = %d, want %d", got, test.line)
			}
			if got := TreeSitterRowFromSourceLine(test.line); got != int(test.row) {
				t.Fatalf("tree-sitter row = %d, want %d", got, test.row)
			}
		})
	}
	if IsKnownSourceLine(UnknownSourceLine) || TreeSitterRowFromSourceLine(UnknownSourceLine) != -1 {
		t.Fatal("zero must remain the unknown public source line")
	}
}
