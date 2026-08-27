package tsitter

import (
	"errors"
	"sync"
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Tree wraps the underlying *ts.Tree syntax tree object.
type Tree struct {
	mu    sync.RWMutex
	inner *ts.Tree
}

// WrapTree wraps the native syntax tree into the current adapter-layer Tree object.
// For internal use by the parser package only.
func WrapTree(t *ts.Tree) *Tree { return &Tree{inner: t} }

// Inner returns the underlying native *ts.Tree pointer. For internal logic only.
func (t *Tree) Inner() *ts.Tree {
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.inner
}

// RootNode returns the root node of the syntax tree.
// The language identifier is bound in advance so that traversing the entire tree and querying
// node types requires no CGO calls.
func (t *Tree) RootNode() *Node {
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.inner == nil {
		return nil
	}
	return t.rootNodeLocked()
}

func (t *Tree) rootNodeLocked() *Node {
	root := t.inner.RootNode()
	if root == nil {
		return nil
	}
	return &Node{
		inner:   *root,
		valid:   true,
		langKey: unsafe.Pointer(root.Language().Inner),
	}
}

// WithRootNode invokes fn while the native tree remains open and protected from Close.
func (t *Tree) WithRootNode(fn func(*Node) error) error {
	if t == nil {
		return errors.New("tree-sitter tree: tree is nil")
	}
	if fn == nil {
		return errors.New("tree-sitter tree: callback is nil")
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.inner == nil {
		return errors.New("tree-sitter tree: tree is closed")
	}
	root := t.rootNodeLocked()
	if root == nil {
		return errors.New("tree-sitter tree: root node is nil")
	}
	return fn(root)
}

// Close releases the C-layer resources held by the syntax tree to avoid memory leaks.
func (t *Tree) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner != nil {
		t.inner.Close()
		t.inner = nil
	}
}
