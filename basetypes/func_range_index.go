package basetypes

import "sort"

// FuncRange describes the source line span owned by a function or method.
type FuncRange struct {
	ID        string
	StartLine int
	EndLine   int
}

// FuncRangeIndex caches function and method line ranges for one extraction result.
// The index is immutable after construction and is valid only while the result's
// function and method nodes remain unchanged.
type FuncRangeIndex struct {
	ranges []FuncRange
	root   *funcRangeTree
}

type funcRangeEntry struct {
	value FuncRange
	order int
}

type funcRangeTree struct {
	entry    funcRangeEntry
	left     *funcRangeTree
	right    *funcRangeTree
	minStart int
	maxEnd   int
}

// BuildFuncRangeIndex builds or returns the cached function range index.
func BuildFuncRangeIndex(result *ExtractionResult) *FuncRangeIndex {
	if result == nil {
		return nil
	}
	if result.FuncRangeIndex != nil {
		return result.FuncRangeIndex
	}

	index := &FuncRangeIndex{
		ranges: make([]FuncRange, 0, countFunctionNodes(result.Nodes)),
	}
	for _, node := range result.Nodes {
		if !isFunctionNode(node) {
			continue
		}
		index.ranges = append(index.ranges, FuncRange{
			ID:        node.ID,
			StartLine: node.StartLine,
			EndLine:   node.EndLine,
		})
	}
	index.root = buildFuncRangeTree(index.ranges)
	result.FuncRangeIndex = index
	return index
}

// Ranges returns a copy of the cached ranges for read-only traversal.
func (i *FuncRangeIndex) Ranges() []FuncRange {
	if i == nil {
		return nil
	}
	ranges := make([]FuncRange, len(i.ranges))
	copy(ranges, i.ranges)
	return ranges
}

// FindEnclosingFunc returns the innermost function containing a source line.
func (i *FuncRangeIndex) FindEnclosingFunc(line int) string {
	if i == nil {
		return ""
	}
	var best *funcRangeEntry
	findEnclosingFunc(i.root, line, &best)
	if best == nil {
		return ""
	}
	return best.value.ID
}

// FindByRange returns the function whose emitted source range exactly matches the given span.
func (i *FuncRangeIndex) FindByRange(startLine, endLine int) string {
	return i.FindByRangeAt(startLine, endLine, 0)
}

// FindByRangeAt returns the range occurrence at a zero-based occurrence index.
func (i *FuncRangeIndex) FindByRangeAt(startLine, endLine, occurrence int) string {
	if i == nil {
		return ""
	}
	if occurrence < 0 {
		return ""
	}
	seen := 0
	for _, current := range i.ranges {
		if current.StartLine == startLine && current.EndLine == endLine {
			if seen == occurrence {
				return current.ID
			}
			seen++
		}
	}
	return ""
}

// buildFuncRangeTree builds a balanced interval tree from function ranges.
func buildFuncRangeTree(ranges []FuncRange) *funcRangeTree {
	entries := make([]funcRangeEntry, len(ranges))
	for index, current := range ranges {
		entries[index] = funcRangeEntry{value: current, order: index}
	}
	sort.SliceStable(entries, func(left, right int) bool {
		if entries[left].value.StartLine != entries[right].value.StartLine {
			return entries[left].value.StartLine < entries[right].value.StartLine
		}
		return entries[left].value.EndLine < entries[right].value.EndLine
	})
	return buildFuncRangeTreeNode(entries)
}

// buildFuncRangeTreeNode builds one balanced interval-tree node and its children.
func buildFuncRangeTreeNode(entries []funcRangeEntry) *funcRangeTree {
	if len(entries) == 0 {
		return nil
	}
	middle := len(entries) / 2
	node := &funcRangeTree{
		entry: entries[middle], minStart: entries[middle].value.StartLine,
		maxEnd: entries[middle].value.EndLine,
	}
	node.left = buildFuncRangeTreeNode(entries[:middle])
	node.right = buildFuncRangeTreeNode(entries[middle+1:])
	if node.left != nil {
		node.minStart = minInt(node.minStart, node.left.minStart)
		node.maxEnd = maxInt(node.maxEnd, node.left.maxEnd)
	}
	if node.right != nil {
		node.minStart = minInt(node.minStart, node.right.minStart)
		node.maxEnd = maxInt(node.maxEnd, node.right.maxEnd)
	}
	return node
}

// findEnclosingFunc visits only tree branches whose span can contain the line.
func findEnclosingFunc(node *funcRangeTree, line int, best **funcRangeEntry) {
	if node == nil || line < node.minStart || line > node.maxEnd {
		return
	}
	findEnclosingFunc(node.left, line, best)
	if line >= node.entry.value.StartLine && line <= node.entry.value.EndLine && isBetterFuncRange(node.entry, *best) {
		entry := node.entry
		*best = &entry
	}
	findEnclosingFunc(node.right, line, best)
}

// isBetterFuncRange applies the historical smallest-range-first selection rule.
func isBetterFuncRange(candidate funcRangeEntry, current *funcRangeEntry) bool {
	if current == nil {
		return true
	}
	candidateSize := candidate.value.EndLine - candidate.value.StartLine
	currentSize := current.value.EndLine - current.value.StartLine
	return candidateSize < currentSize || (candidateSize == currentSize && candidate.order < current.order)
}

// minInt returns the smaller integer.
func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

// maxInt returns the larger integer.
func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

// countFunctionNodes counts function and method nodes in an extraction result.
func countFunctionNodes(nodes []*Node) int {
	count := 0
	for _, node := range nodes {
		if isFunctionNode(node) {
			count++
		}
	}
	return count
}

// isFunctionNode reports whether a node contributes a function range.
func isFunctionNode(node *Node) bool {
	return node != nil && (node.Kind == KindFunction || node.Kind == KindMethod)
}
