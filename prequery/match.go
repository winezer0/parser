package prequery

import (
	ts "github.com/tree-sitter/go-tree-sitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// sourceColumnFromTreeSitterPoint converts a Tree-sitter query point column to the public one-based column.
func sourceColumnFromTreeSitterPoint(column uint) int {
	return int(column) + 1
}

// matchScratch is a reusable scratch container.
// It holds the capture-result map and node data slice for a single EachMatch call.
// Reused globally via a pool to reduce heap allocations from repeatedly creating maps
// and slices, mitigating memory churn in high-frequency query scenarios.
type matchScratch struct {
	captures map[string]*CapturedNode
	nodes    []CapturedNode
}

// EachMatch
// Note: an earlier attempt added a string-interning table inside EachMatch to deduplicate
// repeated identifiers (e.g. kmalloc, printk in kernel C code) and reduce Utf8Text copy
// overhead. However, benchmarking against the linux/drivers directory showed that total
// runtime **increased by 11–13 seconds**: the pool-only baseline took 51.4s; interning with
// clear-on-return took 62.6s; interning with data retention took 64.6s.
// Analysis: identifier repetition is not high (most captures are file-local function/variable
// names, not a small set of high-frequency common functions), so the map-operation overhead
// of string deduplication outweighs the allocation savings. Retaining the intern table across
// calls causes unbounded map growth, further slowing lookups.
// Conclusion: the current approach of copying Utf8Text directly is stable; the pool-only
// design is retained and string interning is not used.

// EachMatch executes a precompiled query and invokes the callback for each match.
//
// [High-frequency path contract]
// During a single EachMatch call, the QueryResult.Captures map and the *CapturedNode
// objects inside it are **reused memory** that is returned to the pool at the end of
// the call. The caller must process each result **synchronously** inside the callback
// fn; do not retain references to Captures or *CapturedNode across iterations — the
// underlying memory is overwritten in place. To defer processing, copy the text, line
// numbers, raw node, etc. into a caller-owned struct.
//
// Optimization goal: this mechanism eliminates the heap allocations from repeatedly
// creating maps and instantiating CapturedNode on every match, dramatically reducing
// memory churn during large-repository indexing. In a 35000-file Linux drivers directory
// indexing scenario, pre-optimization cumulative allocations reached 5.5GB; pooling
// significantly improves this.
func EachMatch(pq *PreparedQuery, node *sitter.Node, src []byte, fn func(QueryResult)) {
	if pq == nil || fn == nil {
		return
	}
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	if pq.q == nil {
		return
	}
	if node == nil || node.Inner() == nil {
		return
	}
	cursor := getCursor()
	defer putCursor(cursor)

	scratch := getMatchScratch()
	defer putMatchScratch(scratch)

	if err := pq.q.WithInner(func(query *ts.Query) error {
		iter := cursor.Matches(query, node.Inner(), src)
		for {
			match := iter.Next()
			if match == nil {
				break
			}
			if len(match.Captures) == 0 {
				continue
			}

			// Clear the current match result container in place: the map and node slice
			// memory are reused. clear runs in linear time, but capture counts are typically
			// very small (usually fewer than 8), so the cost is negligible.
			clear(scratch.captures)
			if cap(scratch.nodes) < len(match.Captures) {
				scratch.nodes = make([]CapturedNode, len(match.Captures))
			} else {
				scratch.nodes = scratch.nodes[:len(match.Captures)]
			}

			for i, c := range match.Captures {
				nodeCopy := c.Node
				name := pq.captureName(c.Index)
				sp := nodeCopy.StartPosition()
				ep := nodeCopy.EndPosition()
				scratch.nodes[i] = CapturedNode{
					Text:      nodeCopy.Utf8Text(src),
					StartLine: int(sp.Row),
					EndLine:   int(ep.Row),
					StartCol:  sourceColumnFromTreeSitterPoint(sp.Column),
					EndCol:    sourceColumnFromTreeSitterPoint(ep.Column),
					Node:      node.WrapVal(nodeCopy),
				}
				scratch.captures[name] = &scratch.nodes[i]
			}
			fn(QueryResult{Captures: scratch.captures})
		}
		return nil
	}); err != nil {
		return
	}
}
