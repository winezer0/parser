package forest

// This file contains auxiliary positioning utilities for the forest generic parser.
// Working with the tags.scm rules, it binds code call-relationship attribution.
// Core role: identify which function/method a given line of code belongs to, then attach
// function-call and symbol-reference edges to the corresponding outer function node.

import (
	"github.com/winezer0/parser/basetypes"
)

// funcRange records the source line range of a single function/method.
// Used to locate call statements inside a function and attribute reference relationships
// to their enclosing outer function.
type funcRange struct {
	id        string
	startLine int
	endLine   int
}

// buildFuncRanges iterates over all generated nodes and extracts the line-range information
// of every function and method. Implementation: uses linear traversal — a typical file
// contains only hundreds of definition nodes, so traversal cost is very low. Subsequent
// line-based function lookup also uses this list linearly; overall performance meets the
// needs of regular file parsing.
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	if result == nil {
		return nil
	}
	var ranges []funcRange
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		// Forest defs that can host a call: anything code-bearing.
		switch n.Kind {
		case basetypes.KindFunction, basetypes.KindMethod:
			ranges = append(ranges, funcRange{
				id: n.ID, startLine: n.StartLine, endLine: n.EndLine,
			})
		}
	}
	return ranges
}

// findEnclosingFunc finds the **innermost** function/method that contains the given line number.
// Parameters: ranges — list of function line ranges; line — the 1-based source line to match.
// Returns: the enclosing function node ID, or an empty string if no match.
// Rules:
// 1. If the line falls outside every function range → return empty.
// 2. If multiple nested functions exist (e.g. closures, inner functions) → prefer
//    the innermost one (smallest span).
func findEnclosingFunc(ranges []funcRange, line int) string {
	bestID := ""
	bestSpan := 0
	for _, r := range ranges {
		if line < r.startLine || line > r.endLine {
			continue
		}
		span := r.endLine - r.startLine
		if bestID == "" || span < bestSpan {
			bestID = r.id
			bestSpan = span
		}
	}
	return bestID
}
