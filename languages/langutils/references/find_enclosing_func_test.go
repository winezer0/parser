package references

import "testing"

// TestFindEnclosingFuncNested tests nested function scenarios (HIST-001 regression testing).
// Make sure FindEnclosingFunc returns the innermost (smallest scope) function.
func TestFindEnclosingFuncNested(t *testing.T) {
	ranges := []FuncRange{
		{ID: "outer", StartLine: 1, EndLine: 20},
		{ID: "inner", StartLine: 5, EndLine: 15},
		{ID: "innermost", StartLine: 8, EndLine: 12},
	}
	cases := []struct {
		name string
		line int
		want string
	}{
		{"outer_only", 2, "outer"},
		{"inner_range", 6, "inner"},
		{"innermost_range", 10, "innermost"},
		{"boundary_start", 5, "inner"},
		{"boundary_end", 15, "inner"},
		{"no_match", 100, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FindEnclosingFunc(ranges, tc.line)
			if got != tc.want {
				t.Errorf("FindEnclosingFunc(line=%d) = %q, want %q", tc.line, got, tc.want)
			}
		})
	}
}

// TestFindEnclosingFuncEqualSpan Returns the first occurrence when testing the same range.
func TestFindEnclosingFuncEqualSpan(t *testing.T) {
	ranges := []FuncRange{
		{ID: "first", StartLine: 1, EndLine: 10},
		{ID: "second", StartLine: 1, EndLine: 10},
	}
	got := FindEnclosingFunc(ranges, 5)
	if got != "first" {
		t.Errorf("expected 'first' for equal spans, got %q", got)
	}
}

// TestFindEnclosingFuncEmpty tests for empty scope.
func TestFindEnclosingFuncEmpty(t *testing.T) {
	if got := FindEnclosingFunc(nil, 5); got != "" {
		t.Errorf("expected empty string for nil ranges, got %q", got)
	}
	if got := FindEnclosingFunc([]FuncRange{}, 5); got != "" {
		t.Errorf("expected empty string for empty ranges, got %q", got)
	}
}
