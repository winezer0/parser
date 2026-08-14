package basetypes

import (
	"strconv"
	"testing"
)

func TestBuildFuncRangeIndexCachesRanges(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "outer", Kind: KindFunction, StartLine: 2, EndLine: 20},
		{ID: "inner", Kind: KindFunction, StartLine: 8, EndLine: 12},
		{ID: "field", Kind: KindField, StartLine: 9, EndLine: 9},
	}}

	first := BuildFuncRangeIndex(result)
	second := BuildFuncRangeIndex(result)
	if first == nil || first != second {
		t.Fatalf("index was not cached: first=%p second=%p", first, second)
	}
	if got := first.Ranges(); len(got) != 2 || got[0].ID != "outer" || got[1].ID != "inner" {
		t.Fatalf("unexpected ranges: %#v", got)
	}
	if got := first.FindEnclosingFunc(9); got != "inner" {
		t.Fatalf("FindEnclosingFunc(9) = %q, want inner", got)
	}
	if got := first.FindEnclosingFunc(3); got != "outer" {
		t.Fatalf("FindEnclosingFunc(3) = %q, want outer", got)
	}
	if got := first.FindEnclosingFunc(30); got != "" {
		t.Fatalf("FindEnclosingFunc(30) = %q, want empty", got)
	}
}

func TestFuncRangeIndexPreservesEqualRangeOrder(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "first", Kind: KindFunction, StartLine: 4, EndLine: 8},
		{ID: "second", Kind: KindFunction, StartLine: 4, EndLine: 8},
	}}

	if got := BuildFuncRangeIndex(result).FindEnclosingFunc(6); got != "first" {
		t.Fatalf("FindEnclosingFunc(6) = %q, want first", got)
	}
}

func TestFuncRangeIndexFindByRangeAtPreservesOccurrenceOrder(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "first", Kind: KindFunction, StartLine: 1, EndLine: 1},
		{ID: "second", Kind: KindFunction, StartLine: 1, EndLine: 1},
	}}
	index := BuildFuncRangeIndex(result)
	if got := index.FindByRangeAt(1, 1, 0); got != "first" {
		t.Fatalf("first range occurrence = %q, want first", got)
	}
	if got := index.FindByRangeAt(1, 1, 1); got != "second" {
		t.Fatalf("second range occurrence = %q, want second", got)
	}
}

func TestFuncRangeIndexRangesAreReadOnly(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "function", Kind: KindFunction, StartLine: 2, EndLine: 8},
	}}
	index := BuildFuncRangeIndex(result)
	ranges := index.Ranges()
	ranges[0].ID = "mutated"
	if got := index.FindEnclosingFunc(4); got != "function" {
		t.Fatalf("FindEnclosingFunc(4) = %q after range mutation, want function", got)
	}
}

func TestBuildFuncRangeIndexNilResult(t *testing.T) {
	if got := BuildFuncRangeIndex(nil); got != nil {
		t.Fatalf("BuildFuncRangeIndex(nil) = %p, want nil", got)
	}
}

func TestAddNodeInvalidatesFuncRangeIndex(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "existing", Kind: KindFunction, StartLine: 1, EndLine: 4},
	}}
	first := BuildFuncRangeIndex(result)
	result.AddNode(&Node{ID: "added", Kind: KindMethod, StartLine: 8, EndLine: 10})

	second := BuildFuncRangeIndex(result)
	if first == second {
		t.Fatal("function range index was not invalidated")
	}
	if got := second.FindEnclosingFunc(9); got != "added" {
		t.Fatalf("FindEnclosingFunc(9) = %q, want added", got)
	}
}

func TestAddNodeKeepsFuncRangeIndexForNonFunctionNode(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "function", Kind: KindFunction, StartLine: 1, EndLine: 4},
	}}
	first := BuildFuncRangeIndex(result)
	result.AddNode(&Node{ID: "closure", Kind: KindClosure, StartLine: 2, EndLine: 3})

	if got := BuildFuncRangeIndex(result); got != first {
		t.Fatalf("non-function node invalidated index: first=%p second=%p", first, got)
	}
}

func TestFuncRangeIndexMatchesLinearReference(t *testing.T) {
	ranges := []FuncRange{
		{ID: "outer", StartLine: 2, EndLine: 30},
		{ID: "middle", StartLine: 7, EndLine: 22},
		{ID: "inner", StartLine: 11, EndLine: 15},
		{ID: "same-span-first", StartLine: 18, EndLine: 20},
		{ID: "same-span-second", StartLine: 18, EndLine: 20},
		{ID: "single-line", StartLine: 25, EndLine: 25},
	}
	result := &ExtractionResult{}
	for _, r := range ranges {
		result.AddNode(&Node{ID: r.ID, Kind: KindFunction, StartLine: r.StartLine, EndLine: r.EndLine})
	}
	index := BuildFuncRangeIndex(result)
	for line := 0; line <= 32; line++ {
		t.Run("line_"+strconv.Itoa(line), func(t *testing.T) {
			want := linearEnclosingFunc(ranges, line)
			if got := index.FindEnclosingFunc(line); got != want {
				t.Fatalf("FindEnclosingFunc(%d) = %q, want %q", line, got, want)
			}
		})
	}
}

// linearEnclosingFunc provides the reference implementation for index tests.
func linearEnclosingFunc(ranges []FuncRange, line int) string {
	bestID := ""
	bestSize := int(^uint(0) >> 1)
	for _, r := range ranges {
		if line < r.StartLine || line > r.EndLine {
			continue
		}
		size := r.EndLine - r.StartLine
		if size < bestSize {
			bestID = r.ID
			bestSize = size
		}
	}
	return bestID
}
