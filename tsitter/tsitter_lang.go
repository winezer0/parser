// Package tsitter is a lightweight compatibility adapter layer for go-tree-sitter.
// Design goal: the external API style fully mirrors the smacker/go-tree-sitter legacy API,
// so that ~90 language parsers in the project can migrate by only changing their import paths —
// method names and function signatures remain unchanged.
//
// This adapter wraps the Tree-sitter native core types (Node, Tree, Parser, Query) and maps
// their fields and methods:
//  1. Method alias: Type() maps to the underlying Kind().
//  2. Text retrieval: Content(src) maps to the underlying Utf8Text(src).
//  3. Position struct: StartPoint/EndPoint are normalized to StartPosition/EndPosition,
//     with Row and Column stored as uint32.
//  4. Child-index adaptation: internally converts between int and uint index types while
//     keeping the external calling convention consistent.
//  5. Wraps the native ParseWithOptions to provide a context-aware, incremental-parse ParseCtx method.
//
// Note: cursor-based query traversal logic is not exposed by this package; the upper-level parser
// package uses the official native API directly for that.
//
// This is a compatibility shim, not a ground-up re-wrap of Tree-sitter. The core purpose is smooth
// migration: existing project code depended on the smacker/go-tree-sitter legacy library; after
// switching the underlying implementation to the official go-tree-sitter, this layer translates
// methods, fields, and types.

package tsitter

import (
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Language represents a parseable programming-language instance.
// Here it is exposed directly as a type alias for the underlying ts.Language.
// Purpose: lets each grammar subpackage return the native *ts.Language pointer directly,
// avoiding extra wrapping/conversion.
type Language = ts.Language

// NewLanguage creates a language instance from a raw C grammar pointer.
// Intended for internal use by each language adapter subpackage.
func NewLanguage(ptr unsafe.Pointer) *Language { return ts.NewLanguage(ptr) }
