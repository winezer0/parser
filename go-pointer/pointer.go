// Package pointer is a drop-in, sharded replacement for github.com/mattn/go-pointer.
// The original library uses a single global RWMutex guarding one map[unsafe.Pointer]any.
// Every CGo call that passes a data payload (notably tree-sitter's Parser.ParseWithOptions)
// contends on that lock. Under parallel parsing load, the global lock becomes a throughput
// bottleneck: profiling during a cold start of the background service showed 71 out of 100
// goroutines blocked on this lock at the same time.
//
// This implementation is fully API-compatible (Save, Restore, Unref signatures unchanged);
// swapping it in requires only a replace directive in go.mod, with no changes to go-tree-sitter
// or any other dependent code. Internally, storage is split into numShards independent
// mutex+map groups; the shard is selected from the pointer's address bits. Because C.malloc
// returns distinct addresses for distinct allocations, concurrent Save calls are automatically
// distributed across shards, reducing lock contention.
//
// The shard count is deliberately set to 64, an over-provisioned value. Each shard costs
// only the tiny overhead of an empty map header and an empty mutex. The parsing worker pool
// typically matches the CPU core count (12–16 on mainstream hardware). The generous shard
// reserve ensures idle shards remain available even if the worker pool is later expanded.
package pointer

// #include <stdlib.h>
import "C"

import (
	"sync"
	"unsafe"
)

const numShards = 64

type shard struct {
	mu    sync.Mutex
	store map[unsafe.Pointer]any
}

var shards [numShards]shard

func init() {
	for i := range shards {
		shards[i].store = make(map[unsafe.Pointer]any)
	}
}

// shardFor selects the shard for a given pointer address.
// On all platforms Go supports, C.malloc returns addresses aligned to at least 8 bytes.
// The low 3 bits are first shifted out to remove the alignment signature, then the result
// is taken modulo numShards to distribute addresses uniformly across all 64 shards.
func shardFor(ptr unsafe.Pointer) *shard {
	return &shards[(uintptr(ptr)>>3)%numShards]
}

// Save stores the given value v and returns a C-style unique pointer that can be passed
// across the CGo boundary. The original value v can later be recovered via Restore.
// If v is nil, this function also returns nil, preserving the original library's
// interface contract and accommodating callers that pass optional payloads.
func Save(v any) unsafe.Pointer {
	if v == nil {
		return nil
	}

	// Allocate a single byte via C to obtain a unique, valid C pointer to use as the
	// storage key. The C side never dereferences this byte; it only passes the pointer
	// back to our Restore callback. The actual value v always resides in Go memory;
	// the pointer serves purely as an index.
	ptr := unsafe.Pointer(C.malloc(C.size_t(1)))
	if ptr == nil {
		panic("go-pointer: malloc returned nil")
	}

	s := shardFor(ptr)
	s.mu.Lock()
	s.store[ptr] = v
	s.mu.Unlock()
	return ptr
}

// Restore returns the value previously stored by Save for the given pointer ptr.
// It returns nil if ptr is nil or the entry has already been released via Unref.
func Restore(ptr unsafe.Pointer) any {
	if ptr == nil {
		return nil
	}
	s := shardFor(ptr)
	s.mu.Lock()
	v := s.store[ptr]
	s.mu.Unlock()
	return v
}

// Unref removes the stored value for pointer ptr and frees the underlying C memory.
// Calling with nil is safe. This method is paired 1:1 with Save; callers typically
// defer Unref(ptr) immediately after Save.
func Unref(ptr unsafe.Pointer) {
	if ptr == nil {
		return
	}
	s := shardFor(ptr)
	s.mu.Lock()
	delete(s.store, ptr)
	s.mu.Unlock()
	C.free(ptr)
}
