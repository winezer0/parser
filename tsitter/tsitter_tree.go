package tsitter

import (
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
