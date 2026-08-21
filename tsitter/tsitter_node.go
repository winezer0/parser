package tsitter

import (
	"sync"
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Node wraps the underlying *ts.Node, exposing method names compatible with the legacy smacker style.
// The node's lifetime matches its owning syntax tree. The struct is backed by a single C struct field,
// so value-copy overhead is minimal.
type Node struct {
	// Underlying native Tree-sitter node instance.
	inner ts.Node

	// Marks whether this node is a valid instance, distinguishing zero-value from real nodes.
	valid bool

	// langKey: stable C-pointer identifier for the language this node belongs to.
	// Propagated downward from the root node so that Type() can resolve the node type
	// via the language lookup table without any CGO calls or memory allocation.
	// An empty value means the language is not tagged; Type() will then derive the
	// language automatically (slightly slower, but still correct).
	langKey unsafe.Pointer
}

// WrapNode wraps a native node from the new API into the current adapter-layer Node object.
// The language identifier is resolved and bound in advance, ensuring zero memory allocation
// during subsequent node traversal.
func WrapNode(n ts.Node) *Node {
	return &Node{inner: n, valid: true, langKey: unsafe.Pointer(n.Language().Inner)}
}

// WrapVal wraps a native ts.Node derived from the current node (e.g. a query capture node).
// Inherits the source node's language identifier so that Type() calls on the new node and its
// children require no CGO and produce no memory allocation.
func (n *Node) WrapVal(c ts.Node) *Node {
	if n == nil || !n.valid {
		return nil
	}
	return &Node{inner: c, valid: true, langKey: n.langKey}
}

// SetInner overwrites the native ts.Node wrapped by this object and marks the node as valid.
// Supports reusing an existing Node instance from an object pool or underlying slice, avoiding
// a new allocation on every query match.
// Reference implementation: the EachMatch method in parser/treesitter_node.go.
// Note: the caller must ensure the instance already exists; **must not be called on a nil pointer**.
func (n *Node) SetInner(inner ts.Node) {
	n.inner = inner
	n.valid = true
}

// wrap wraps a nullable native *ts.Node obtained by traversing from the current node,
// inheriting the current node's language identifier. Guarantees zero memory allocation
// during Type() calls across the entire syntax tree traversal. Returns nil for nil input.
func (n *Node) wrap(c *ts.Node) *Node {
	if c == nil {
		return nil
	}
	return &Node{inner: *c, valid: true, langKey: n.langKey}
}

// Inner returns the underlying native ts.Node pointer. For internal query execution logic only.
func (n *Node) Inner() *ts.Node {
	if n == nil || !n.valid {
		return nil
	}
	return &n.inner
}

// Type returns the node type name (e.g. identifier, function_declaration, etc.).
func (n *Node) Type() string {
	if n == nil || !n.valid {
		return ""
	}
	return internedKind(n.inner, n.langKey)
}

// Content returns the UTF-8 text content corresponding to the node, sourced from the original
// source byte slice.
func (n *Node) Content(src []byte) string {
	if n == nil || !n.valid {
		return ""
	}
	return n.inner.Utf8Text(src)
}

// StartPoint returns the node's start row and column position.
func (n *Node) StartPoint() Point {
	if n == nil || !n.valid {
		return Point{}
	}
	return fromTSPoint(n.inner.StartPosition())
}

// EndPoint returns the node's end position (pointing to the character after the node content).
func (n *Node) EndPoint() Point {
	if n == nil || !n.valid {
		return Point{}
	}
	return fromTSPoint(n.inner.EndPosition())
}

// StartByte returns the node's start byte offset in the source.
func (n *Node) StartByte() uint32 {
	if n == nil || !n.valid {
		return 0
	}
	return uint32(n.inner.StartByte())
}

// EndByte returns the node's end byte offset in the source (pointing to the byte after the content).
func (n *Node) EndByte() uint32 {
	if n == nil || !n.valid {
		return 0
	}
	return uint32(n.inner.EndByte())
}

// ChildCount returns the total number of children (both named and anonymous).
func (n *Node) ChildCount() uint32 {
	if n == nil || !n.valid {
		return 0
	}
	return uint32(n.inner.ChildCount())
}

// NamedChildCount returns the number of named child nodes.
func (n *Node) NamedChildCount() uint32 {
	if n == nil || !n.valid {
		return 0
	}
	return uint32(n.inner.NamedChildCount())
}

// Child returns the child node at the given index (both named and anonymous). Returns nil for
// an out-of-range index.
func (n *Node) Child(i int) *Node {
	if n == nil || !n.valid || i < 0 {
		return nil
	}
	return n.wrap(n.inner.Child(uint(i)))
}

// NamedChild returns the **named** child node at the given index. Returns nil for an out-of-range index.
func (n *Node) NamedChild(i int) *Node {
	if n == nil || !n.valid || i < 0 {
		return nil
	}
	return n.wrap(n.inner.NamedChild(uint(i)))
}

// ChildByFieldName finds the child node for the given field name. Returns nil if no match.
func (n *Node) ChildByFieldName(name string) *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.ChildByFieldName(name))
}

// FieldNameForChild returns the field name for the child node at the given index.
// Returns an empty string when the child has no field name.
func (n *Node) FieldNameForChild(i int) string {
	if n == nil || !n.valid || i < 0 {
		return ""
	}
	return n.inner.FieldNameForChild(uint32(i))
}

// Parent returns the parent node of the current node, or nil if the node is the root.
func (n *Node) Parent() *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.Parent())
}

// NextSibling returns the next sibling node (both named and anonymous), or nil if none.
func (n *Node) NextSibling() *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.NextSibling())
}

// PrevSibling returns the previous sibling node (both named and anonymous), or nil if none.
func (n *Node) PrevSibling() *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.PrevSibling())
}

// NextNamedSibling returns the next **named** sibling node, or nil if none.
func (n *Node) NextNamedSibling() *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.NextNamedSibling())
}

// PrevNamedSibling returns the previous **named** sibling node, or nil if none.
func (n *Node) PrevNamedSibling() *Node {
	if n == nil || !n.valid {
		return nil
	}
	return n.wrap(n.inner.PrevNamedSibling())
}

// IsNamed reports whether this node is a named node in the grammar rules.
func (n *Node) IsNamed() bool { return n != nil && n.valid && n.inner.IsNamed() }

// IsMissing reports whether this node is a MISSING node auto-inserted by the parser to fix syntax errors.
func (n *Node) IsMissing() bool { return n != nil && n.valid && n.inner.IsMissing() }

// IsError reports whether this node is a dedicated ERROR node produced by a syntax error.
func (n *Node) IsError() bool { return n != nil && n.valid && n.inner.IsError() }

// HasError reports whether the subtree rooted at this node contains any syntax error nodes.
func (n *Node) HasError() bool { return n != nil && n.valid && n.inner.HasError() }

// String returns the S-expression string representing the node, useful for visualizing the syntax tree.
func (n *Node) String() string {
	if n == nil || !n.valid {
		return ""
	}
	return n.inner.ToSexp()
}

// Id returns a stable numeric identifier for the underlying node.
// Safe to use as a map key; the value remains consistent across multiple wraps of the same native node.
// Note: the current adapter layer creates a new *Node instance on every traversal, so pointer identity
// cannot be relied upon for uniqueness — this ID is used instead.
func (n *Node) Id() uintptr {
	if n == nil || !n.valid {
		return 0
	}
	return n.inner.Id()
}

// Equal reports whether two wrapped nodes correspond to the same underlying Tree-sitter native node.
// Pointer == comparison is not recommended: node traversal frequently creates new wrapper instances,
// so pointer addresses are not meaningful.
func (n *Node) Equal(other *Node) bool {
	if n == nil || other == nil || !n.valid || !other.valid {
		return n == other
	}
	return n.inner.Equals(other.inner)
}

// kindTables is a global cache of node-type names, keyed by language.
// Background and optimization:
// Tree-sitter fixes the total number of node types per language to a small count (typically < 300).
// The native ts.Node.Kind() triggers a CGO call and allocates a new Go string on every invocation.
// In high-volume node traversal, this string conversion once accounted for ~22% of total memory
// allocation — a significant performance bottleneck.
// Optimization: each language builds its complete type-name lookup table exactly once; subsequent
// lookups read directly from the array by index, achieving **zero CGO calls and zero allocation**.
//
// Storage key: the underlying C-layer TSLanguage pointer (a given grammar's pointer is permanently
// unique and stable). sync.Map is chosen because the project supports multi-language, multi-goroutine
// concurrent parsing, and the native concurrent-safe map suits high-concurrency read/write scenarios.
var kindTables sync.Map // key: unsafe.Pointer(*C.TSLanguage)  value: []string

// internedKind reads the node type name from the current language's type cache.
// The cache is built in full on first use for the language; functionally equivalent to the
// native ts.Node.Kind(). Principle: the underlying ts_node_type works by looking up the name
// from the language instance + symbol ID. Fallback: when the symbol ID is out of range, the
// native Kind() method is used (this does not occur with standard grammars).
func internedKind(n ts.Node, key unsafe.Pointer) string {
	// key is the node's language identifier, set during wrapping.
	// If key is nil, the node was constructed on an untagged path and requires a slower derivation
	// to ensure Type() still returns the correct result.
	if key == nil {
		key = unsafe.Pointer(n.Language().Inner)
	}
	id := n.KindId()
	v, ok := kindTables.Load(key)
	if !ok {
		lang := n.Language()
		cnt := lang.NodeKindCount()
		names := make([]string, cnt)
		for i := uint32(0); i < cnt; i++ {
			names[i] = lang.NodeKindForId(uint16(i))
		}
		v, _ = kindTables.LoadOrStore(key, names)
	}
	names := v.([]string)
	if int(id) < len(names) {
		return names[id]
	}
	return n.Kind()
}
