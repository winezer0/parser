package basetypes

// HandlerCtx 处理器上下文，聚合各语言提取器的公共状态 TODO 实际没有怎么被调用 需要优化
// 各语言通过 Get/Set 存取语言扩展数据（如 tenv、aliases、annotationSeen 等）
type HandlerCtx struct {
	TypeEnv map[string]string // 类型环境（局部变量→类型名）
	Imports map[string]string // 导入映射（别名→导入路径）
	Seen    map[string]bool   // 全局去重
	extras  map[string]any    // 语言扩展数据
}

// NewHandlerCtx 创建处理器上下文
func NewHandlerCtx() *HandlerCtx {
	return &HandlerCtx{
		TypeEnv: make(map[string]string),
		Imports: make(map[string]string),
		Seen:    make(map[string]bool),
		extras:  make(map[string]any),
	}
}

// Get 获取语言扩展数据
func (c *HandlerCtx) Get(key string) any { return c.extras[key] }

// Set 设置语言扩展数据
func (c *HandlerCtx) Set(key string, val any) { c.extras[key] = val }

// GetTyped 类型安全地从 HandlerCtx 获取值
// 用法：hc, ok := GetTyped[rustHandlerContext](ctx, "key")
func GetTyped[T any](ctx *HandlerCtx, key string) (*T, bool) {
	v := ctx.Get(key)
	if v == nil {
		return nil, false
	}
	t, ok := v.(*T)
	return t, ok
}
