// Package pointer 包是 github.com/mattn/go-pointer 的**分片式无缝替代实现**。
// 原库使用一把全局读写锁，独占保护唯一的 map[unsafe.Pointer]any 映射表；
// 所有通过 CGo 传递数据负载的调用场景（典型如 tree-sitter 的 Parser.ParseWithOptions 方法）
// 都会争抢这把锁。在并行解析的高负载下，这把全局锁会成为**吞吐量瓶颈**。
// 后台服务冷启动的性能分析数据显示，约 100 个协程里，同一时间有 71 个因等待该锁而阻塞。
//
// 本实现完全兼容原库接口（Save、Restore、Unref 函数签名保持不变），
// 只需在 go.mod 中使用 replace 指令即可完成替换，无需修改 go-tree-sitter
// 或其他任何依赖代码。内部存储被拆分为 numShards 组相互独立的「互斥锁+映射表」组合；
// 根据指针的内存地址位选择对应分片。由于 C.malloc 会为不同内存分配返回不同地址，
// 并发执行 Save 操作时，请求会自动分散到各个分片，有效缓解锁竞争。
//
// 分片数量刻意设置为 64，做了**超额冗余配置**。每个分片仅占用空映射表头和
// 空互斥锁的极小开销；解析工作协程池大小通常等于 CPU 核心数，主流设备一般为 12~16 核。
// 预留充足分片，即便后续扩容工作协程池，也能保证有空闲分片可用。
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

// shardFor 根据指针地址选取对应的分片。
// 在 Go 支持的所有平台中，C.malloc 分配的内存地址至少按 8 字节对齐；
// 因此先右移去掉低 3 位，消除内存对齐带来的地址特征，
// 再对结果取模，就能将地址均匀分散到全部 64 个分片中。
func shardFor(ptr unsafe.Pointer) *shard {
	return &shards[(uintptr(ptr)>>3)%numShards]
}

// Save 存储传入的值 v，并返回一个可在 CGo 间传递的 C 风格唯一指针，
// 后续可通过 Restore 函数还原出原始值 v。
// 若入参 v 为 nil，本函数也返回 nil，以此兼容原库的接口约定，
// 适配各类传递可选负载数据的调用方。
func Save(v any) unsafe.Pointer {
	if v == nil {
		return nil
	}

	// 调用 C 接口分配单字节内存，以此得到唯一且合法的 C 指针，用作存储键。
	// C 侧永远不会解引用该字节数据，仅会把这个指针回传给我们的 Restore 回调函数。
	// 原始值 v 的数据始终存放在 Go 内存中，该指针仅起到索引作用。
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

// Restore 根据指针 ptr 返回 Save 先前存储的对应值。
// 若 ptr 为 nil，或对应的资源已执行 Unref 释放，则返回 nil。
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

// Unref 移除指针 ptr 对应的存储值，并释放底层 C 内存。
// 传入 nil 调用也不会报错。该方法与 Save 一一配对使用，
// 调用方通常在执行 Save 后立即通过 defer 延迟执行 Unref(ptr)。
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
