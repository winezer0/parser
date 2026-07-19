package basetypes

// 引用上下文常量
// 用于标识符号被引用时所处的语义场景，与 graphify 模块 REFERENCE_CONTEXTS 定义保持一致
// 支持代码引用场景筛选：仅查询该类型作为参数、返回值、字段、调用等指定使用位置
const (
	// RefContextParameterType 符号用作函数参数类型
	RefContextParameterType = "parameter_type"
	// RefContextReturnType 符号用作函数返回值类型
	RefContextReturnType = "return_type"
	// RefContextField 符号用作结构体/类成员字段
	RefContextField = "field"
	// RefContextValue 符号作为普通变量/字面量值使用
	RefContextValue = "value"
	// RefContextType 符号作为通用类型引用
	RefContextType = "type"
	// RefContextAttribute 符号用作属性/成员属性
	RefContextAttribute = "attribute"
	// RefContextGenericArg 符号用作泛型参数
	RefContextGenericArg = "generic_arg"
	// RefContextCall 符号被直接调用（函数/方法调用场景）
	RefContextCall = "call"
	// RefContextCallback marks a function referenced as a value to be invoked
	// later — registered as a callback / handler rather than called directly.
	RefContextCallback = "callback"
	// RefContextTemplate marks a reference that originates from a markup
	// template render site (`<Child />` in a Vue/Svelte/Astro component) rather
	// than from code. find_usages can then separate "rendered here" usages from
	// code-level references and show each positioned render location.
	RefContextTemplate = "template"
)

// RefContextOf 判定关联边对应的符号引用上下文类型
// 优先级规则：
// 1. 优先读取边元数据 Meta[MetaRefContext]，语言解析器可提前标记特殊场景（如泛型参数），优先级最高
// 2. 无手动标记时，结合关联边类型、起始节点类型自动推导引用场景
// 3. 无对应引用场景的边，统一返回空字符串
//
// 推导规则：
// - 返回值关系 → 函数返回值类型
// - 类型绑定关系：参数节点→参数类型、字段节点→成员字段、变量/常量/局部变量→普通值、其余→通用类型
// - 注解关系 → 属性/注解
// - 读写关系 → 普通值引用
// - 引用、实现、继承、组合、别名、重写 → 类型引用
// - 调用、实例化 → 函数/方法调用
func RefContextOf(e *Edge, fromKind NodeKind) string {
	// 边实例为空，直接返回空
	if e == nil {
		return ""
	}

	// 优先使用解析器预先标记的引用上下文（最高优先级）
	if e.Meta != nil {
		if c, _ := e.Meta[MetaRefContext].(string); c != "" {
			return c
		}
		if isTemplate, _ := e.Meta[RefContextTemplate].(bool); isTemplate {
			return RefContextTemplate
		}
	}

	// 根据关联边类型推导引用上下文
	switch e.Kind {
	case EdgeReturns:
		// 返回值关系：标记为函数返回值类型
		return RefContextReturnType

	case EdgeTypedAs:
		// 类型绑定关系，再根据起始节点细分场景
		switch fromKind {
		case KindParam:
			// 来源为函数参数：参数类型
			return RefContextParameterType
		case KindField:
			// 来源为结构体字段：成员字段
			return RefContextField
		case KindVariable, KindConstant, KindLocal:
			// 来源为变量/常量/局部变量：普通值引用
			return RefContextValue
		}
		// 其他节点：通用类型引用
		return RefContextType

	case EdgeAnnotated:
		// 注解/装饰器关系：属性引用
		return RefContextAttribute

	case EdgeReads, EdgeWrites:
		// 读取、写入关系：普通值引用
		return RefContextValue

	case EdgeReferences, EdgeImplements, EdgeExtends, EdgeComposes, EdgeAliases, EdgeOverrides:
		// 引用、接口实现、类继承、组合、别名、方法重写：类型引用
		return RefContextType

	case EdgeCalls, EdgeInstantiates:
		// 函数调用、实例化：调用场景
		return RefContextCall
	}

	// 无匹配引用场景，返回空字符串
	return ""
}
