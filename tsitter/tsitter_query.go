package tsitter

import (
	"errors"
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Query wraps a compiled Tree-sitter query rule.
// Capture names are pre-cached so that looking up a name by ID is O(1) and requires no CGO.
type Query struct {
	mu    sync.RWMutex
	inner *ts.Query // underlying native query instance
	names []string  // pre-cached list of capture names
}

// NewQuery compiles a query object from a pattern and target language.
// Parameter order matches the legacy interface (query text, language instance) to accommodate
// the calling convention of each language adapter subpackage.
func NewQuery(pattern []byte, lang *Language) (*Query, error) {
	if lang == nil {
		return nil, errors.New("tree-sitter query: language is nil")
	}
	q, qerr := ts.NewQuery(lang, string(pattern))
	if qerr != nil {
		return nil, errors.New(qerr.Error())
	}
	return &Query{inner: q, names: q.CaptureNames()}, nil
}

// Inner returns the underlying native query object pointer. For internal query execution only.
func (q *Query) Inner() *ts.Query {
	if q == nil {
		return nil
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.inner
}

// WithInner invokes fn while the native query remains open and protected from Close.
func (q *Query) WithInner(fn func(*ts.Query) error) error {
	if q == nil {
		return errors.New("tree-sitter query: query is nil")
	}
	if fn == nil {
		return errors.New("tree-sitter query: callback is nil")
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.inner == nil {
		return errors.New("tree-sitter query: query is closed")
	}
	return fn(q.inner)
}

// CaptureNames returns a copy of the query capture names.
func (q *Query) CaptureNames() []string {
	if q == nil {
		return nil
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	return append([]string(nil), q.names...)
}

// Close releases the underlying C resources held by the query object.
func (q *Query) Close() {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.inner != nil {
		q.inner.Close()
		q.inner = nil
	}
}

// CaptureNameForId returns the capture name for a given capture ID in constant time.
func (q *Query) CaptureNameForId(id uint32) string {
	if q == nil {
		return ""
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	if int(id) >= len(q.names) {
		return ""
	}
	return q.names[id]
}
