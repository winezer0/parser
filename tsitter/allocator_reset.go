// Package tsitter
// 高性能旁路修复说明：
// 上游 tree-sitter/go-tree-sitter(v0.25.0) 会在包初始化时注册一套 Go 中转分配器：
// 通过 ts_set_allocator 绑定自定义内存函数，底层 C 申请内存时会先回调到 Go 层，再由 Go 调用 C 标准库接口。
// 这就形成了 C → Go → C 的多层跳转链路。
// 在大规模代码仓库索引场景下，该中转逻辑成为严重 CPU 瓶颈：
// 性能采样显示 `_cgoexp_…go_malloc` 占用整体 CPU 约 35%，实际索引速度相比旧版基准下降至原来的 1/3。
//
// 本包通过自定义初始化逻辑修复：
// 在当前包 init 阶段重新调用 ts_set_allocator 并传入空指针，
// 告知底层 C 库**直接使用系统标准 libc 内存分配接口**，移除 Go 中转层。
//
// 符号与链接说明：
// ts_set_allocator 由上游包的 CGO 归档文件对外暴露，此处通过 extern 声明并复用同一链接目标。
//
// 初始化顺序保障：
// Go 按导入依赖顺序执行 init 函数。当前 tsitter 包依赖上游 tree_sitter 包，
// 因此上游先完成初始化、注册中转分配器，本包后执行并重置分配器，最终以本次设置生效。
//
// 安全说明：
// Tree-sitter 官方提示：已创建对象后切换分配器存在风险，要求新旧分配器内存状态兼容。
// 此处两套分配器底层最终都调用标准 C malloc/free，内存状态完全一致，
// 因此可以安全移除中转层，不会引发内存错乱、泄漏或野指针问题。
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

// 包初始化：统一替换全局内存分配器，消除 C/Go 多层跳转开销
func init() {
	C.gortex_use_libc_allocator()
}
