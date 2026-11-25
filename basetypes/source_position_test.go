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
	columnTests := []struct {
		name     string
		column   uint32
		public   int
		internal int
	}{
		{name: "first column", column: 0, public: 1, internal: 0},
		{name: "later column", column: 9, public: 10, internal: 9},
	}
	for _, test := range columnTests {
		t.Run(test.name, func(t *testing.T) {
			if got := SourceColumnFromTreeSitterColumn(test.column); got != test.public {
				t.Fatalf("source column = %d, want %d", got, test.public)
			}
			if got := TreeSitterColumnFromSourceColumn(test.public); got != test.internal {
				t.Fatalf("tree-sitter column = %d, want %d", got, test.internal)
			}
		})
	}
	if IsKnownSourceColumn(UnknownSourceColumn) || TreeSitterColumnFromSourceColumn(UnknownSourceColumn) != -1 {
		t.Fatal("zero must remain the unknown public source column")
	}
	parameterTests := []struct {
		name     string
		internal int
		public   int
	}{
		{name: "first parameter", internal: 0, public: 1},
		{name: "later parameter", internal: 2, public: 3},
		{name: "invalid parameter", internal: -1, public: 0},
	}
	for _, test := range parameterTests {
		t.Run(test.name, func(t *testing.T) {
			if got := ParameterIndexFromZeroBased(test.internal); got != test.public {
				t.Fatalf("parameter index = %d, want %d", got, test.public)
			}
		})
	}
	if IsKnownParameterIndex(UnknownParameterIndex) || ZeroBasedParameterIndexFromParameterIndex(UnknownParameterIndex) != -1 {
		t.Fatal("zero must remain the unknown public parameter index")
	}
}

// TestProtocolLineConversions covers first-line and unknown protocol boundaries.
func TestProtocolLineConversions(t *testing.T) {
	for _, test := range []struct{ protocol, source int }{{-1, 0}, {0, 1}, {9, 10}} {
		if got := SourceColumnFromZeroBased(test.protocol); got != test.source {
			t.Fatalf("source column = %d, want %d", got, test.source)
		}
		if got := SourceLineFromZeroBased(test.protocol); got != test.source {
			t.Fatalf("source line = %d, want %d", got, test.source)
		}
		if got := ZeroBasedLineFromSourceLine(test.source); got != test.protocol {
			t.Fatalf("protocol line = %d, want %d", got, test.protocol)
		}
	}
}
