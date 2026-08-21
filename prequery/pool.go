package prequery

import (
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/parser/tsitter"
)

// parserPool is a pool of *sitter.Parser instances, reused across ParseFile calls.
// Purpose: each indexing worker allocates a parser once instead of repeatedly creating
// and destroying the underlying C TSParser for every file, reducing overhead.
//
// Pooling rule: only the parser from the **most recently successful parse** is cached.
// Rationale: if parsing is cancelled during the tree-sitter tree-balancing phase, the
// underlying C parser's internal canceled_balancing flag is set and cannot be cleared
// by ts_parser_reset. Reusing such a parser for ts_parser_parse would trigger an assertion
// failure and abort. Therefore, when a parse returns an error, the parser is closed
// directly and not returned to the pool; Reset() alone cannot repair a broken parser.
var parserPool = sync.Pool{
	New: func() any { return tsitter.NewParser() },
}

// getParser retrieves a parser from the pool and sets its language.
func getParser(lang *tsitter.Language) (*tsitter.Parser, error) {
	p := parserPool.Get().(*tsitter.Parser)
	if err := p.SetLanguage(lang); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

// putParser returns a parser to the pool after a successful parse.
// Reset clears references to the parsed tree, old tree, etc., preventing pooled
// parsers from holding memory indefinitely. Only call this when parsing succeeds.
// Do not reuse a parser that failed: the underlying C parser's canceled_balancing
// flag cannot be cleared by Reset, so failed parsers are closed instead of pooled.
func putParser(p *tsitter.Parser) {
	if p == nil {
		return
	}
	p.Reset()
	parserPool.Put(p)
}

// cursorPool is a pool of ts.QueryCursor instances, reused across query executions.
// The cursor is stateless and starts a fresh iteration on each Matches() call,
// making pool reuse safe.
var cursorPool = sync.Pool{
	New: func() any { return ts.NewQueryCursor() },
}

func getCursor() *ts.QueryCursor { return cursorPool.Get().(*ts.QueryCursor) }

func putCursor(c *ts.QueryCursor) { cursorPool.Put(c) }

var matchScratchPool = sync.Pool{
	New: func() any {
		return &matchScratch{
			captures: make(map[string]*CapturedNode, 8),
			nodes:    make([]CapturedNode, 0, 8),
		}
	},
}

func getMatchScratch() *matchScratch {
	return matchScratchPool.Get().(*matchScratch)
}

func putMatchScratch(s *matchScratch) {
	if s == nil {
		return
	}
	// Cap the slice capacity to prevent extreme cases from holding memory permanently.
	// This avoids pathological files (e.g. auto-generated headers with 50k matches)
	// from producing oversized buffers that remain allocated for the entire process
	// lifetime. Normal kernel C code rarely exceeds 256 captures; beyond that, the
	// slice is reset to a small capacity and reallocated on next use.
	if cap(s.nodes) > 256 {
		s.nodes = make([]CapturedNode, 0, 8)
	}
	clear(s.captures)
	matchScratchPool.Put(s)
}
