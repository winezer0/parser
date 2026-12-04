package prequery

import (
	"fmt"
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/parser/tsitter"
)

// PreparedQuery is a precompiled tree-sitter query object that can be reused
// across multiple parse calls. It is recommended to compile it once during
// extractor initialization and hold it for the lifetime of the process.
// The query object is read-only and thread-safe, avoiding the performance cost
// of recompiling via CGO on every call during large-repository indexing.
type PreparedQuery struct {
	mu sync.RWMutex
	q  *tsitter.Query
	// names is a cached mapping from capture index to capture name, built once at compile time.
	// The native ts.Query.CaptureNameForId crosses the CGO boundary and allocates a new string
	// each time. A single file can trigger tens of thousands of such calls, producing significant
	// allocations, so the names are pre-cached for performance.
	names []string
}

// CapturedNode stores information about a single captured tree-sitter syntax node.
type CapturedNode struct {
	Text      string        // Raw text content of the node.
	StartLine int           // Start line, 0-based per tree-sitter convention.
	EndLine   int           // End line, 0-based.
	StartCol  int           // One-based UTF-8 byte column; zero means unknown.
	EndCol    int           // One-based UTF-8 byte column; zero means unknown.
	Node      *tsitter.Node // Pointer to the underlying tree-sitter node.
}

// NodeText extracts the text content of a tree-sitter node from the source bytes.
func NodeText(node *tsitter.Node, src []byte) string {
	return node.Content(src)
}

// QueryResult represents a single match from a tree-sitter query.
type QueryResult struct {
	Captures map[string]*CapturedNode // Map of capture name to captured node information.
}

// NewPreparedQuery compiles a tree-sitter query pattern for the given language.
// The returned PreparedQuery is safe for concurrent use across multiple goroutines
// when combined with the pooled query cursor.
func NewPreparedQuery(pattern string, lang *tsitter.Language) (*PreparedQuery, error) {
	q, err := tsitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter query compile: %w", err)
	}
	// Compile the query and pre-cache all capture names for faster subsequent queries.
	return &PreparedQuery{q: q, names: q.CaptureNames()}, nil
}

// MustPreparedQuery is the asserted version of NewPreparedQuery.
// It panics if compilation fails. Suitable for hard-coded query patterns inside
// extractors: these are compile-time constants, so a compile error indicates a
// defect in the extractor itself rather than a runtime data problem, and the
// process should fail fast during initialization.
func MustPreparedQuery(pattern string, lang *tsitter.Language) *PreparedQuery {
	q, err := NewPreparedQuery(pattern, lang)
	if err != nil {
		panic(err)
	}
	return q
}

// captureName returns the name for a given capture index.
// It reads from the local cache slice first; only when the index is out of range
// (e.g. a query instance whose cache was not properly built) does it return an empty name.
func (pq *PreparedQuery) captureName(id uint32) string {
	if int(id) < len(pq.names) {
		return pq.names[id]
	}
	return ""
}

// Close releases the underlying query. After Close the PreparedQuery
// must not be used.
func (pq *PreparedQuery) Close() {
	if pq == nil {
		return
	}
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if pq.q != nil {
		pq.q.Close()
		pq.q = nil
	}
}

// runQuery is the core query iteration logic (high-frequency hot path).
// It drives the query cursor through all matches, copying captured node data before
// advancing (to avoid the reused buffer being overwritten), then assembles the
// standardized query result set required by extractors.
func runQuery(pq *PreparedQuery, node *tsitter.Node, src []byte) []QueryResult {
	if node == nil || node.Inner() == nil {
		return nil
	}
	cursor := getCursor()
	defer putCursor(cursor)

	var results []QueryResult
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
			qr := QueryResult{Captures: make(map[string]*CapturedNode, len(match.Captures))}
			for _, c := range match.Captures {
				// c.Node is a value type; copying it detaches from the cursor's
				// per-match buffer so the pointer stays valid after Next().
				nodeCopy := c.Node
				name := pq.captureName(c.Index)
				sp := nodeCopy.StartPosition()
				ep := nodeCopy.EndPosition()
				qr.Captures[name] = &CapturedNode{
					Text:      nodeCopy.Utf8Text(src),
					StartLine: int(sp.Row),
					EndLine:   int(ep.Row),
					StartCol:  sourceColumnFromTreeSitterPoint(sp.Column),
					EndCol:    sourceColumnFromTreeSitterPoint(ep.Column),
					Node:      node.WrapVal(nodeCopy),
				}
			}
			results = append(results, qr)
		}
		return nil
	}); err != nil {
		return nil
	}
	return results
}

// RunQuery executes a tree-sitter S-expression query against the given syntax node,
// returning all matches and their captures. Note: this method recompiles the query
// on every call. For high-frequency use, prefer RunPrepared with a precompiled query.
func RunQuery(pattern string, lang *tsitter.Language, node *tsitter.Node, src []byte) ([]QueryResult, error) {
	q, err := tsitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter query compile: %w", err)
	}
	defer q.Close()
	// Wrap in a PreparedQuery struct and delegate to the core query logic.
	return runQuery(&PreparedQuery{q: q, names: q.CaptureNames()}, node, src), nil
}

// RunPrepared executes a match query against the given syntax node using a precompiled
// query object, returning all matches and their captures.
func RunPrepared(pq *PreparedQuery, node *tsitter.Node, src []byte) []QueryResult {
	if pq == nil {
		return nil
	}
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	if pq.q == nil {
		return nil
	}
	return runQuery(pq, node, src)
}
