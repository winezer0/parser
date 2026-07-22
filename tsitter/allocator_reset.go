// Package tsitter
// High-performance bypass fix explanation:
// The upstream tree-sitter/go-tree-sitter (v0.25.0) registers a Go relay allocator at package init:
// it binds custom memory functions via ts_set_allocator so that when the underlying C layer
// allocates memory it first calls back into Go, which then calls the C standard library.
// This creates a C → Go → C multi-hop chain.
// In large-scale code-repository indexing scenarios, this relay logic becomes a severe CPU bottleneck:
// profiling shows `_cgoexp_…go_malloc` consuming ~35% of total CPU, with actual indexing speed
// dropping to about 1/3 of the legacy baseline.
//
// This package fixes the issue via custom initialization:
// during this package's init, it re-calls ts_set_allocator with a nil pointer, instructing the
// underlying C library to use the system's standard libc memory allocation directly and removing
// the Go relay layer.
//
// Symbol and linkage notes:
// ts_setAllocator is exposed by the upstream package's CGO archive; here it is declared via
// extern and linked against the same target.
//
// Init ordering guarantee:
// Go executes init functions in import-dependency order. The current tsitter package depends on
// the upstream tree_sitter package, so the upstream initializes first (registering the relay
// allocator), and this package runs afterward and resets the allocator — the last setting wins.
//
// Safety notes:
// Tree-sitter officially warns that switching allocators after objects have been created is
// risky and requires the old and new allocators' memory states to be compatible. In this case,
// both allocators ultimately call the standard C malloc/free, so their memory states are fully
// consistent. The relay layer can therefore be safely removed without risking memory corruption,
// leaks, or dangling pointers.
package tsitter

/*
extern void ts_set_allocator(
	void *(*new_malloc)(unsigned long),
	void *(*new_calloc)(unsigned long, unsigned long),
	void *(*new_realloc)(void *, unsigned long),
	void (*new_free)(void *)
);

static void gortex_use_libc_allocator(void) {
	ts_set_allocator(0, 0, 0, 0);
}
*/
import "C"

// Package init: replace the global memory allocator to eliminate the C/Go multi-hop overhead.
func init() {
	C.gortex_use_libc_allocator()
}
