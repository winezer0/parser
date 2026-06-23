package basetypes

// 函数调用返回值使用场景常量（ReturnUsage）
// 专门标记调用方如何处理被调用函数的返回值
// 由语言解析器在生成 EdgeCalls 调用关联边时写入 Edge.Meta，
// 该标记全局持久生效，跨后端服务、重新索引后依然保留
const (
	// ReturnUsageDiscarded 直接丢弃返回值
	// 函数作为独立表达式语句执行，或所有返回值均赋值给空白标识符（如 Go _, _ = f()）
	ReturnUsageDiscarded = "discarded"

	// ReturnUsageAssigned 接收并赋值给变量/字段
	// 函数返回结果完整绑定到自定义变量、结构体字段等
	ReturnUsageAssigned = "assigned"

	// ReturnUsagePartiallyIgnored 部分忽略返回值
	// 多返回值函数，仅接收部分结果，剩余返回值使用空白标识符忽略（如 Go v, _ := f()）
	ReturnUsagePartiallyIgnored = "partially_ignored"

	// ReturnUsageReturned 作为当前函数返回值向上透出
	// 调用语句直接位于 return 语句中，或表达式函数/匿名函数尾部隐式返回
	ReturnUsageReturned = "returned"

	// ReturnUsageGoroutine 由 Go 协程启动调用
	// 通过 go 语句异步执行，返回值无法被外部获取、观测
	ReturnUsageGoroutine = "goroutine"

	// ReturnUsageDeferred 延迟执行调用
	// Go 语言 defer 延迟调用，执行时机延后，返回值处理规则特殊
	ReturnUsageDeferred = "deferred"

	// ReturnUsageArgument 作为其他函数的入参/链式调用接收方
	// 当前函数返回值直接传入另一个函数，或作为链式调用的调用主体
	ReturnUsageArgument = "argument"

	// ReturnUsageCondition 用于条件判断表达式
	// 调用语句位于 if、for、while、switch 等条件判断语句中
	ReturnUsageCondition = "condition"
)

// 旧版置信度分类标签常量（历史兼容使用）
const (
	// ConfLabelExtracted 原生结构化提取，可信度最高
	ConfLabelExtracted = "EXTRACTED"
	// ConfLabelInferred 算法推断生成，可信度中等
	ConfLabelInferred = "INFERRED"
	// ConfLabelAmbiguous 结果存在歧义，可信度较低
	ConfLabelAmbiguous = "AMBIGUOUS"
)
