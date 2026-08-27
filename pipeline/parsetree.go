package pipeline

import (
	"errors"
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// ParseTree is a reference-counted parse-tree handle.
// Wraps a tree-sitter syntax tree along with its source bytes, produced by language extractors.
// The indexer dispatches this instance to various extractors and post-processors; each consumer
// must call the release method to decrement the reference count when done.
//
// Lifecycle: the reference count defaults to 1 on creation. Consumers that need to retain the
// handle long-term (e.g. cross-call caching) must call Acquire to increment the count, and call
// Release when finished. One-shot read-and-discard scenarios need not touch the count — the
// creator releases it uniformly.
//
// Concurrency safety: reference-count changes and native tree access are serialized with mu.
type ParseTree struct {
	tree   *tsitter.Tree // tree-sitter native syntax tree
	src    []byte        // associated source bytes
	lang   string        // associated programming language name
	mu     sync.RWMutex
	refs   int32 // reference counter guarded by mu
	closed bool
}

// Compile-time check: ensures *ParseTree implements basetypes.ParseTreeHandle.
var _ basetypes.ParseTreeHandle = (*ParseTree)(nil)

// NewParseTree wraps a parsed tree-sitter syntax tree, associating it with source bytes and language.
// The returned handle starts with a reference count of 1; the creator must call Close or Release
// to free the resource when done.
func NewParseTree(tree *tsitter.Tree, src []byte, lang string) *ParseTree {
	pt := &ParseTree{tree: tree, src: append([]byte(nil), src...), lang: lang}
	pt.refs = 1
	return pt
}

// Tree returns a borrowed native syntax tree instance.
// Callers must keep this ParseTree alive; WithTree is preferred for bounded access.
func (pt *ParseTree) Tree() *tsitter.Tree {
	if pt == nil {
		return nil
	}
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	if pt.closed {
		return nil
	}
	return pt.tree
}

// WithTree invokes fn while the parse tree remains open and protected from Release.
func (pt *ParseTree) WithTree(fn func(*tsitter.Tree) error) error {
	if pt == nil {
		return errors.New("parse tree is nil")
	}
	if fn == nil {
		return errors.New("parse tree callback is nil")
	}
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	if pt.closed || pt.tree == nil {
		return errors.New("parse tree is closed")
	}
	return fn(pt.tree)
}

// Source returns a copy of the source bytes associated with this parse tree.
func (pt *ParseTree) Source() []byte {
	if pt == nil {
		return nil
	}
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	return append([]byte(nil), pt.src...)
}

// Lang returns the language identifier for this parse tree (e.g. go, typescript, etc.).
func (pt *ParseTree) Lang() string {
	if pt == nil {
		return ""
	}
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	return pt.lang
}

// Acquire increments the reference count by one.
// Every Acquire call must be paired with a matching Release.
func (pt *ParseTree) Acquire() {
	if pt == nil {
		return
	}
	pt.mu.Lock()
	defer pt.mu.Unlock()
	if pt.closed || pt.refs <= 0 {
		return
	}
	pt.refs++
}

// Release decrements the reference count by one; when the count reaches zero the underlying
// syntax tree resource is closed. Safe to call with nil.
func (pt *ParseTree) Release() {
	if pt == nil {
		return
	}
	pt.mu.Lock()
	if pt.closed || pt.refs <= 0 {
		pt.mu.Unlock()
		return
	}
	pt.refs--
	if pt.refs > 0 {
		pt.mu.Unlock()
		return
	}
	tree := pt.tree
	pt.tree = nil
	pt.closed = true
	pt.mu.Unlock()
	if tree != nil {
		tree.Close()
	}
}

// Close is an alias for Release. Adapts to the io.Closer interface for convenient use with defer.
func (pt *ParseTree) Close() {
	pt.Release()
}

// HasParseErrors checks whether the syntax tree contains any parse error nodes (ERROR or MISSING).
// Returns nil if the ParseTree is empty. Some non-Go language extractors intentionally discard the
// tree; this design avoids false positive error detection when no tree is present.
func (pt *ParseTree) HasParseErrors() bool {
	if pt == nil {
		return false
	}
	hasErrors := false
	if err := pt.WithTree(func(tree *tsitter.Tree) error {
		root := tree.RootNode()
		if root != nil {
			hasErrors = root.HasError()
		}
		return nil
	}); err != nil {
		return false
	}
	return hasErrors
}

// CountParseErrors counts all ERROR and MISSING error nodes in the syntax tree.
// Used to produce parse-error metrics that help the indexing health-check module identify problem files.
// Returns 0 when the tree is nil.
func (pt *ParseTree) CountParseErrors() int {
	if pt == nil {
		return 0
	}
	count := 0
	if err := pt.WithTree(func(tree *tsitter.Tree) error {
		root := tree.RootNode()
		if root != nil {
			walkParseErrors(root, &count)
		}
		return nil
	}); err != nil {
		return 0
	}
	return count
}

// nodeTypeError is the error node type identifier.
const nodeTypeError = "ERROR"

// walkParseErrors recursively traverses all nodes in the syntax tree, accumulating the error-node count.
func walkParseErrors(n *tsitter.Node, count *int) {
	if n == nil {
		return
	}
	if n.Type() == nodeTypeError || n.IsMissing() {
		*count++
	}
	childCount := int(n.ChildCount())
	for i := 0; i < childCount; i++ {
		walkParseErrors(n.Child(i), count)
	}
}
