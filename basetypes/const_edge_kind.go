package basetypes

type EdgeKind string

const (
	// EdgeImports 标记普通导入依赖边，对应代码里的 import 导入语句
	// 包含默认导入、命名导入、命名空间导入等各类直接引入模块的写法：
	// import x from "mod" / import { x } from "mod" / import * as ns from "mod"
	// 依赖流向：文件 → 未解析导入::<模块路径>[::<原始导入名>]
	// 和 EdgeReExports（重导出边）做区分：
	// 该边代表当前文件内部实际引用、消费目标模块的内容，并非仅转发导出；
	// 导入时使用的别名存放于 Edge.Alias 字段。
	EdgeImports EdgeKind = "imports"

	// EdgeReExports 用于标记：当前文件向外转发导出另一个模块中绑定的变量/类型
	// 对应前端常见的桶文件写法：`export { x } from "模块路径"`、
	// `export * from "模块路径"`、`export * as 命名空间 from "模块路径"`。
	// 依赖边流向规则：
	// 当前文件 → 未解析导入项::<模块路径>[::<原始导出名>]
	// 该类型与 EdgeImports（普通导入边）做区分，
	// 目的是让依赖遍历逻辑能分清两种关系：
	// 1）当前文件仅转发暴露目标模块的导出接口（属于传递中转节点）；
	// 2）当前文件真正内部消费、使用目标模块的内容。
	// 重命名后的导出名称存储在 Edge.Alias 字段中。
	EdgeReExports EdgeKind = "re_exports"

	// EdgeContains ：文件节点通过该关联边关联其下属非代码符号类子节点。
	// 当前主要用于关联导入节点，未来也会承载归属文件的注释标记、测试数据等对象。
	// 这类对象并非由文件**定义**，只是被文件所包含，因此不使用 EdgeDefines。
	// 区分两种关联边后，查询纯代码定义可使用 EdgeDefines；
	// 查询文件全部关联对象则合并两类边。
	// 磁盘文件子图查询依赖该合并逻辑，可一次性获取文件所有关联节点。
	EdgeContains EdgeKind = "contains"

	// EdgeDefines 符号定义关系：载体节点 定义 代码符号
	// 方向：定义载体 → 被定义符号
	// 例：文件/结构体/类 定义函数、变量、常量、接口、枚举
	EdgeDefines EdgeKind = "defines"

	// EdgeCalls 函数调用关系：调用方 调用 目标函数/方法
	// 方向：调用方 → 被调用方
	// 用于构建函数调用链、调用树、代码依赖链路
	EdgeCalls EdgeKind = "calls"

	// EdgeInstantiates 类型实例化关系：代码位置 实例化 类/结构体
	// 方向：实例化代码 → 目标类型
	// 例：new 创建对象、初始化结构体、实体类实例化
	EdgeInstantiates EdgeKind = "instantiates"

	// EdgeImplements 接口实现关系：实现类/结构体 实现 接口/抽象类型
	// 方向：实现方 → 接口/抽象类型
	// 面向对象语义，用于梳理接口与实现类的对应关系
	EdgeImplements EdgeKind = "implements"

	// EdgeExtends 类型继承/扩展关系：子类 继承 父类/基类
	// 方向：子类/派生类 → 父类/基类
	// 用于分析类继承树、类型拓展关系
	EdgeExtends EdgeKind = "extends"

	// EdgeReferences 通用符号引用关系：代码位置 引用 标识符/变量/类型
	// 方向：引用方 → 被引用符号
	// 广义代码引用，适用于变量、常量、自定义类型等普通标识符依赖
	EdgeReferences EdgeKind = "references"

	// EdgeMemberOf 成员归属关系：成员 隶属于 宿主节点
	// 方向：成员节点 → 所属宿主
	// 例：方法/属性/字段 归属某个类、结构体、接口
	EdgeMemberOf EdgeKind = "member_of"

	// EdgeProvides 资源/服务提供关系：提供方 对外提供 服务/配置/路由/能力
	// 方向：提供方 → 资源/服务节点
	// 通用供给语义：接口路由、配置、服务、数据能力等对外暴露项
	EdgeProvides EdgeKind = "provides"

	// EdgeConsumes 资源/服务消费关系：消费方 使用/订阅 外部资源/服务
	// 方向：消费方 → 资源/服务节点
	// 通用消费语义：订阅消息、读取配置、调用外部服务、使用路由等
	EdgeConsumes EdgeKind = "consumes"

	// EdgeMatches ：用于关联消费方契约节点与匹配成功的提供方契约节点，
	// 支持跨仓库匹配（例如消费端与提供端同时使用 http:GET:/v1/tucks 接口）。
	// 跨服务链路查询路径：
	// 消费方 ←(EdgeConsumesTopic)← 消费契约节点 →(EdgeMatches)→ 提供契约节点 →(EdgeProducesTopic)→ 服务处理函数。
	EdgeMatches EdgeKind = "matches"

	// EdgeBridges 用于将契约桥接节点（KindContractBridge）关联至分组内的各个契约节点（KindContract）。
	// 关联方向：契约桥接节点 → 契约节点。
	// 元数据 side 取值为 provider、consumer 或 both：
	// 当同一ID同时对应服务提供方与消费方、合并为单个契约节点时，取值为 both。
	// 该关联边与 EdgeMatches 一同在契约桥接生成阶段创建。
	// 每次执行契约同步操作时，会先清理旧的桥接数据再重新生成，确保关联关系始终与契约数据保持一致。
	EdgeBridges EdgeKind = "bridges"

	// EdgeAnnotated ：将代码符号与注解/装饰器节点建立关联。
	// 适用场景：各类编程语言注解、标签、装饰器（@Component、@Test、#[derive(Debug)] 等）。
	// 注解节点ID 格式：annotation::<语言>::<注解名称>。
	// 若注解携带参数，关联边元数据会存储截取后的原始参数字符串。
	// 框架路由、中间件调用等逻辑仍由 EdgeProvides / EdgeConsumes 处理；
	// EdgeAnnotated 作为独立查询维度，专门用于检索代码上的注解标记，无需重复解析契约逻辑。
	EdgeAnnotated EdgeKind = "annotated"

	// EdgeTests ：测试函数与被测代码符号之间的关联边。
	// 在索引后置阶段生成：
	// 若调用方为测试函数、目标为普通业务代码， 则在原有 EdgeCalls 基础上额外生成该边。
	// 可快速查询「当前代码被哪些用例测试」，也可筛选出无任何测试覆盖的公开符号。
	// 测试识别依据：文件命名规则 + 函数命名规则；
	// 特殊项目可通过 .gortex.yaml 中的 test_patterns 自定义规则。
	// 该方式基于经验规则识别，存在少量误判，以此换取不依赖外部组件的轻量化解析能力。
	EdgeTests EdgeKind = "tests"

	// EdgeFrameworkEntry ：框架运行时触发代码入口点的关联边。
	// 方向：合成运行时节点 → 被框架调用的文件、函数、方法或类型节点。
	// 该边用于代码审计和可达性分析，避免仅由框架隐式调用的入口点被误判为无引用代码。
	EdgeFrameworkEntry EdgeKind = "framework_entry"

	// EdgeReads / EdgeWrites：细分变量、字段的读写引用关系，替代笼统的引用关联。
	// 赋值、自增、复合赋值等左侧操作生成 EdgeWrites；
	// 其余标识符读取操作生成 EdgeReads。
	// EdgeReferences 仅用于**类型引用**场景。
	// 借助这两组关联边，可精准查询「哪些函数修改了某个字段」。
	// 目前已支持 Go、TypeScript、Python，后续将补齐 Rust、Java 等语言。
	EdgeReads  EdgeKind = "reads"
	EdgeWrites EdgeKind = "writes"

	// EdgeThrows ：函数/方法与它可能抛出的错误、异常类型建立关联。
	// 各语言解析规则：
	// Go：函数返回错误类型，则关联对应错误对象；
	// Python：解析 raise 语句；
	// Java：解析方法 throws 声明；
	// Swift：解析函数 throws / rethrows 关键字；
	// Rust：解析返回值 Result 中的错误泛型参数。
	// 可一键查询代码可能抛出的所有异常类型，也可批量统计所有公开函数的异常契约。
	EdgeThrows EdgeKind = "throws"
	// Coverage edges: 覆盖率相关关联边：
	// 需开启索引配置 index.coverage.[分类].enabled 才会生成；
	// 未知类型会通过置信度降级处理。

	// EdgeParamOf 泛型参数节点关联至所属函数/类型，
	// 与用于枚举成员、普通字段的 EdgeMemberOf 做区分。
	// 该边由抽象语法树解析生成。
	EdgeParamOf EdgeKind = "param_of"

	// EdgeReturns ：函数/方法关联至其返回值类型。
	// Go 多返回值会生成多条关联边。
	// 若类型在源码中显式声明，判定为 ast_inferred；
	// 经语义层深度解析后，升级为 ast_resolved / lsp_resolved 置信等级。
	EdgeReturns EdgeKind = "returns"

	// EdgeTypedAs ：变量、参数、结构体字段、常量关联至其声明的类型。
	// 用于查询「所有使用该类型的对象」，语义范围小于 EdgeReferences。
	EdgeTypedAs EdgeKind = "typed_as"
)
