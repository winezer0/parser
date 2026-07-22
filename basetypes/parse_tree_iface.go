package basetypes

// ParseTreeHandle is the abstract handle for a syntax parse tree.
// Concrete implementations are provided by the pipeline package through tree-sitter CGO,
// while basetypes only defines the behavioral contract.
//
// Design intent:
//   - basetypes is a core types package and should not introduce a CGO dependency.
//   - external modules such as indexers only need this interface to read parse errors
//     and manage parse tree lifecycle.
//   - callers do not need awareness of the underlying tree-sitter tree details.
type ParseTreeHandle interface {
	// Source returns the raw source bytes associated with the parse tree.
	Source() []byte

	// Lang returns the language identifier for the current parse tree, such as go or typescript.
	Lang() string

	// HasParseErrors reports whether the syntax tree contains parse error nodes.
	// It returns false when the handle is nil.
	HasParseErrors() bool

	// CountParseErrors counts ERROR and MISSING nodes in the syntax tree.
	// It returns 0 when the handle is nil.
	CountParseErrors() int

	// Acquire increments the reference count. Every Acquire must be paired with Release.
	Acquire()

	// Release decrements the reference count and frees underlying resources when it reaches zero.
	Release()

	// Close is an alias for Release for io.Closer compatibility.
	Close()
}
