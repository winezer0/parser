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

	// EdgeCaptures ：闭包节点关联至其捕获的外部变量/标识符。
	EdgeCaptures EdgeKind = "captures"

	// EdgeSpawns ：函数异步拉起任务时生成的关联边，
	// 适用于协程、异步函数、Promise、任务池等场景。
	// 在 EdgeCalls 之外单独生成，方便按调用类型做查询过滤。
	// 元数据 mode 取值：goroutine、async、promise、worker_pool。
	EdgeSpawns EdgeKind = "spawns"

	// EdgeSends / EdgeRecvs ：代码与管道类型变量的收发关联。
	// 管道实际类型可通过变量的 EdgeTypedAs 关联边查询。
	EdgeSends EdgeKind = "sends"
	EdgeRecvs EdgeKind = "recvs"

	// EdgeQueries ：代码关联至其执行的数据库表。
	// 解析优先级：字符串 SQL 字面量（基础文本匹配）→ ORM 模型（结构化解析）。
	EdgeQueries EdgeKind = "queries"

	// EdgeReadsCol / EdgeWritesCol：精确到数据库字段级别的读写关联。
	// 若无法解析具体字段，则降级使用表级别关联 EdgeQueries。
	EdgeReadsCol  EdgeKind = "reads_col"
	EdgeWritesCol EdgeKind = "writes_col"

	// EdgeReadsConfig / EdgeWritesConfig：代码与配置项的读写关联，
	// 包含环境变量、Viper 配置、K8s 配置字典、密钥、结构体标签配置等。
	EdgeReadsConfig  EdgeKind = "reads_config"
	EdgeWritesConfig EdgeKind = "writes_config"

	// Capability edges  能力型关联边：由已有关联边二次合成，统一抽象业务能力，
	// 无需针对各语言单独适配，可直接按能力维度查询。

	// EdgeReadsEnv 用于关联函数/方法与其读取的环境变量。
	// 目标节点为标准环境变量节点（类型 KindConfigKey，节点 ID 格式：cfg::env::<变量名>），
	// 该节点同时被基础设施侧的 EdgeUsesEnv 关联边引用。
	// 只需反向遍历此关联边，即可快速查询读取指定环境变量的所有代码。
	// 凡是目标为环境变量类型的 EdgeReadsConfig 关联边，都会同步生成该边。
	EdgeReadsEnv EdgeKind = "reads_env"

	// EdgeExecutesProcess 用于关联函数/方法与其拉起的外部进程。
	// 涵盖 os/exec、subprocess、Runtime.exec 等各类进程调用接口。
	// 关联目标为进程类型节点（类型 KindString，ID 格式：string::process::<调用方式>），
	// 可借此审计所有执行外部命令的代码。该关联边由进程调用类 EdgeCalls 自动合成。
	EdgeExecutesProcess EdgeKind = "executes_process"

	// EdgeAccessesField 用于关联函数/方法与其读写的结构体字段、类成员属性。
	// 该关联边由目标为字段节点的 EdgeReads、EdgeWrites 合并生成，统一封装字段读写能力，便于图谱遍历查询。
	// 元数据 access 取值为 read 或 write，区分操作类型。
	EdgeAccessesField EdgeKind = "accesses_field"

	// EdgeTogglesFlag 关联函数与其读取、变更或注册的功能开关。
	// 元数据 op 取值：read（读取）、write（修改）、register（注册）
	EdgeTogglesFlag EdgeKind = "toggles_flag"

	// EdgeEmits 用于关联函数与其向外发送的日志、监控指标、链路追踪事件。
	// 元数据记录日志级别、指标单位与标签键。
	//
	// 该关联边同时承担发布订阅场景的消息发布能力：
	// 当函数向 NATS、Kafka、RabbitMQ、Redis 等消息中间件，
	//或是进程内 EventEmitter、Socket.IO 通道推送消息时，
	// 此边会指向类型为 KindEvent、且元数据 event_kind 取值为 pubsub 的节点。
	// 消息订阅监听则由 EdgeListensOn 实现。
	// 关联边元数据包含通信组件类型与原始调用方法名，
	// 执行 pubsub 类型分析时，可直接按中间件维度分组统计，无需二次解析。
	EdgeEmits EdgeKind = "emits"

	// EdgeListensOn 将订订阅者/消费者函数与所监听的事件主题节点（KindEvent）建立关联，
	// 对应事件发布订阅层的消息消费端，与负责消息发布的 EdgeEmits 成对使用。
	// 适用于消息中间件订阅（NATS、Kafka、RabbitMQ、Redis 订阅接口）、
	// 以及进程内监听器注册（EventEmitter.on、Socket.IO 监听接口）场景。
	// 目标节点的元数据 event_kind 固定为 pubsub；
	// 该关联边自身会记录通信组件类型与调用方法名。
	// 该关系基于方法名、字符串形式的主题名做启发式识别，属于语法推断结果，
	// 并非严格的类型校验结论，和 EdgeEmits 统一采用可观测数据解析的置信层级。
	EdgeListensOn EdgeKind = "listens_on"

	// EdgeGeneratedBy 用于关联自动生成文件与其对应的原始定义文件，
	// 支持 proto、GraphQL、OpenAPI 等类型的契约文件。
	// 识别依据包含代码生成专用注释、目录归属规则、Go 语言 go:generate 编译指令。
	EdgeGeneratedBy EdgeKind = "generated_by"

	// EdgeDependsOnModule 用于关联文件、代码包或导入语句与对应的模块节点。
	// 每条导入语句都会生成一条该关联边，支持按代码包维度聚合统计。
	EdgeDependsOnModule EdgeKind = "depends_on_module"

	// EdgePackageWorkspaceMember 用于关联包管理工具的工作空间根节点与其下属子包。
	// 包管理工作空间指通过根配置文件统一管理多个子包的工程形态：
	// npm/yarn 根目录 package.json 配置 workspaces 数组、
	// pnpm 配置 pnpm-workspace.yaml 的 packages 列表、
	// Cargo 根目录 Cargo.toml 配置 [workspace] members 均属于此类场景。
	// 关联起点为虚拟的工作空间根节点，格式：pkgws::<包生态>::<根目录>；
	// 关联终点为子包的配置清单文件节点。
	// 索引阶段会解析通配符路径（如 packages/*）并遍历磁盘目录，为每一个实际子目录单独生成一条关联边。
	//
	// 该工作空间是包管理工具自身的概念，与 Gortex 图谱用于隔离全仓库数据的 Node.WorkspaceID 相互独立。
	// 此关联关系由解析配置文件静态得出，置信等级为 ast_resolved。
	EdgePackageWorkspaceMember EdgeKind = "package_workspace_member"

	// EdgeOwns 将团队与对应的文件、目录建立关联，数据取自 CODEOWNERS 配置。
	// 目录级配置会自动拆解为多条文件级关联记录。
	EdgeOwns EdgeKind = "owns"

	// EdgeAuthored 将人员/团队与其最后修改的代码节点建立关联。
	// 关联边元数据包含提交哈希与时间戳；人员节点使用 KindTeam 类型，
	// 通过元数据 kind 标记为 person。 Meta["kind"]="person".
	EdgeAuthored EdgeKind = "authored"

	// EdgeCoveredBy 将函数/方法与对应的测试用例建立关联，元数据中记录代码覆盖率。
	// 该关联边是 EdgeTests 的反向关系，依靠覆盖率指标做区分。
	EdgeCoveredBy EdgeKind = "covered_by"

	// EdgeAliases 用于关联类型别名与其原始基础类型。
	// 该关系区别于 EdgeExtends 表示的新类型/继承关系，
	// 工具可通过关联边类型精准计算代码影响范围。
	EdgeAliases EdgeKind = "aliases"

	// EdgeComposes 用于关联类型与其内嵌、组合或混入的其他类型。
	// 适用场景：Go 结构体内嵌、Rust 特征约束、Python 多继承等。
	// 该关联边与表示新类型定义、类继承、接口扩展的 EdgeExtends 语义相互独立。
	EdgeComposes EdgeKind = "composes"

	// EdgeOverrides 将子类/实现类的方法与被重写的父类/接口方法建立关联。
	// 它属于**方法级**关系，区别于接口实现（EdgeImplements）和类继承层级（EdgeExtends），
	// 后两者均为类型层面关系。当子类声明了与父类签名一致的方法时，
	// 会在生成 EdgeExtends、EdgeImplements 的同时额外生成该关联边。
	// 关系可信度分级：
	// lsp_resolved：由语言服务（LSP）确认重写关系；
	// ast_resolved：父类与子类位于同一编译单元，可通过静态解析判定；
	// ast_inferred：仅依据方法名做经验推断，无法确定父类信息。
	EdgeOverrides EdgeKind = "overrides"

	// EdgeLicensedAs 用于关联文件与其对应的SPDX开源许可证。
	// 优先读取文件头部的许可证标识，若无则沿用仓库根目录的LICENSE文件声明。
	EdgeLicensedAs EdgeKind = "licensed_as"

	// 轻量级代码属性图（CPG）数据流基础关系。
	// 该组关联边在调用图之上构建数据依赖层，
	// agent可直接通过图谱遍历追踪数据流向，无需人工逐行分析源码。
	//
	// 局部变量ID 规则说明：解析器生成数据流关系时，不会为每个局部变量单独创建节点，
	// 而是使用虚拟ID作为关联目标，格式如下：
	//
	//   <ownerID>#local:<name>@+<offsetFromOwnerStartLine>
	//   <所属对象ID>#local:<变量名>@+<相对行偏移量>
	// 其中所属对象ID 为当前变量所在函数、方法或闭包的节点ID；
	// 偏移量 = 局部变量行号（从1开始）− 所属代码对象的起始行号，前缀 `+` 代表相对偏移。
	// 基于偏移量的设计，能保证函数整体上下移动时，局部变量ID 依然稳定；
	// 仅当函数内部、变量定义行上方代码发生改动时，该变量ID 才会变化。
	//
	// 系统同时会为这类虚拟ID 生成对应的局部变量节点（KindLocal），
	// 并通过 （EdgeMemberOf） 关联至所属代码对象。
	// 检索索引会过滤局部变量节点，避免干扰常规名称查询。
	// 这类虚拟ID 可作为合法的关联边端点，支持广度优先遍历（BFS），
	// 但不会额外生成冗余节点，防止函数内临时变量污染整体图谱与检索结果。

	// EdgeHandlesRoute 用于关联请求处理函数与对应的路由契约节点。
	// 当契约类型为 HTTP、gRPC、WebSocket、GraphQL、消息主题时，该关联边会与 EdgeProvides 同步生成，
	// 专门用于查询「哪个代码实现了 /v1/users/:id 路由」这类问题。
	// 作为路由专用关联类型，执行路由分析时仅遍历该边即可，无需加载范围更广的 EdgeProvides 图谱
	//（EdgeProvides 还包含环境变量、OpenAPI 规范、数据迁移脚本、依赖注入标识等关系）。
	// 该关联边的置信等级跟随底层解析器，默认采用静态结构化解析等级 ast_resolved。
	EdgeHandlesRoute EdgeKind = "handles_route"

	// EdgeProducesTopic 用于关联消息发送函数与目标消息主题节点（KindTopic）。
	// 该关联边对应消息中间件场景，作用类似于 HTTP 路由场景下的 EdgeHandlesRoute。
	// 在契约匹配流程中，若 Kafka、RabbitMQ、NATS、Redis 等消息主题契约在当前工作空间内匹配到至少一个消费方，就会生成此关联边；
	// 仅存在发送方、无对应消费方的主题契约，会保留为孤立记录。
	// 作为细分专用关联边，在分析消息发送方、梳理架构链路时，可单独遍历该关系，
	// 无需加载范围更广的 EdgeProvides 图谱。
	// 目标主题节点会记录消息中间件类型与主题名称，图谱遍历过程中无需二次解析虚拟节点 ID。
	// 该关系由契约匹配结果静态生成，置信等级为 ast_resolved。
	EdgeProducesTopic EdgeKind = "produces_topic"

	// EdgeConsumesTopic 对应 EdgeProducesTopic 的消息消费端，
	// 用于将消费函数/方法与其订阅的主题节点（KindTopic）建立关联。
	// 支持的消息中间件类型、契约匹配生成流程、静态解析等级（ast_resolved）均与前者保持一致。
	// 多消费方的广播分发场景可自然适配：同一个主题下存在1个发送方、N个消费方时，
	// 会生成 1 条 EdgeProducesTopic 关联边与 N 条 EdgeConsumesTopic 关联边，
	// 所有关联边均指向同一个主题节点。
	EdgeConsumesTopic EdgeKind = "consumes_topic"

	// EdgeModelsTable 用于将 ORM 模型类型/类与其持久化存储的数据表节点（KindTable）建立关联。
	// 各语言识别规则如下：
	// Go：带有 gorm 标签、或定义 TableName() 方法的结构体
	// Python：配置 __tablename__ / class Meta: db_table 的 SQLAlchemy、Django 模型类
	// Ruby：继承 ApplicationRecord / ActiveRecord::Base 的类，支持自定义表名
	// Java：标注 @Entity 注解的实体类，支持 @Table 注解指定表名
	// TypeScript：TypeORM 中使用 @Entity 并指定表名的实体类
	//
	// 借助该关联边，可直接通过一次图谱查询，快速定位模型对应的数据表、以及数据表所属的模型类，
	// 无需再通过数据迁移脚本、原生SQL做间接关联查询。
	EdgeModelsTable EdgeKind = "models_table"

	// EdgeRendersChild 用于关联父组件与其模板中渲染的子组件，
	//支持 JSX、TSX、Vue、Svelte 等前端模板语法。
	// 该关联边可梳理组件依赖树，无需全局检索组件名称，
	// 就能快速查询「哪些地方使用了目标组件」「当前页面引用了哪些子组件」。
	//
	// 识别采用启发式规则：JSX 语法中首字母大写的标签会被判定为自定义组件，并结合命名解析完成关联；
	// 小写标签统一视为原生 HTML/SVG 基础标签，不生成此关联边，避免图谱产生冗余无效数据。
	EdgeRendersChild EdgeKind = "renders_child"

	// EdgeValueFlow  将一个产生值的位置与同一函数/方法/闭包体内的消费值位置关联起来。
	//它捕获了程序内部的数据依赖关系：
	// 赋值的左操作数↔右操作数、范围源↔归纳变量、返回值↔函数符号。
	//由于两端都位于同一封闭函数内，因此该边界的依赖关系在提取时已完全解决。
	//来源：由构造方式确定为 ast_resolved。
	EdgeValueFlow EdgeKind = "value_flow"

	// EdgeArgOf 用于关联函数调用处的实参表达式与目标函数的形参。
	// 该关联边用于刻画跨函数的参数绑定关系，数据流向为：调用方实参 → 被调用方形参。
	// 解析逻辑与 EdgeCalls 保持一致，初期先关联至目标函数；
	// 后续索引阶段会根据元数据 arg_position 记录的位置，
	// 将关联终点从函数ID改写为对应形参节点ID。
	EdgeArgOf EdgeKind = "arg_of"

	// EdgeReturnsTo 用于关联被调用函数与调用点接收返回值的变量。
	// 示例代码 `x := f(...)` 会生成该关联关系，数据流向：被调用函数 → 赋值语句左值变量。
	// 解析阶段先记录所属调用方ID，并通过元数据 returns_to_call、call_line 占位标记调用位置；
	// 后续索引阶段会结合同调用方、同行号的 EdgeCalls 关联边，将起点修正为解析完成的被调用函数ID。
	EdgeReturnsTo EdgeKind = "returns_to"

	// Infrastructure-graph edges 基础设施图谱关联边，
	// 由 Kubernetes 配置清单、Kustomize、Dockerfile 解析器生成。

	// EdgeConfigures 用于关联工作负载资源与其引用的配置字典（ConfigMap）或密钥（Secret）。
	// 当 Pod、Deployment、StatefulSet、DaemonSet、Job、CronJob 等
	// 工作负载通过 envFrom、  valueFrom 引用配置字典/密钥时，会生成该关联边。
	// 关联方向：使用方（工作负载）→ 提供方（ConfigMap/Secret）。
	// 该关系由配置文件静态解析得出，置信等级为 ast_resolved。
	EdgeConfigures EdgeKind = "configures"

	// EdgeMounts 用于关联K8s工作负载资源与挂载卷来源，
	// 卷来源包括配置字典、密钥、持久卷声明，关联依据为配置中的 spec.volumes 字段。
	// 关联方向：工作负载 → 存储卷资源。
	// 该关系区别于环境变量引用场景的 EdgeConfigures，它代表文件系统层面的挂载关联。
	// 该关系由配置文件静态解析得出，置信等级为 ast_resolved。
	EdgeMounts EdgeKind = "mounts"

	// EdgeExposes 用于关联资源或容器镜像与其对外暴露的端口。
	// 解析来源包括：
	// K8s Service 的 spec.ports 配置、
	// Deployment/Pod 的 containerPorts 配置、
	// Ingress 路由规则、Dockerfile 的 EXPOSE 指令。
	// 关联终点为虚拟端口节点，
	// ID 格式：port::<协议>::<端口号>，
	// 协议支持 tcp、udp、http、https、grpc。
	// 该关系由配置文件静态解析得出，置信等级为 ast_resolved。
	EdgeExposes EdgeKind = "exposes"

	// EdgeDependsOn 用于记录基础设施实体之间的运行时、编译构建依赖关系。
	// 适用场景：Ingress 关联后端 Service、Service 通过标签选择器关联 Pod、Kustomize 子配置关联基础配置、
	// Dockerfile 多阶段构建关联上游阶段/外部基础镜像、各类资源关联容器镜像。
	// 关联方向：依赖方 → 被依赖方，关系由配置静态解析得出，置信等级为 ast_resolved。
	//
	// 该关联边同时用于 dbt、SQLMesh 数据转换图谱，描述数据模型溯源关系：
	// dbt 模型通过 ref() 引用其他模型/基础数据/快照、通过 source() 引用数据源；
	// SQLMesh 模型通过 FROM、JOIN 语句读取其他模型，均会生成此关联。
	// 关联方向统一为：依赖方 → 被依赖方。
	// 可通过遍历该边统一分析基础设施与数据转换有向无环图（DAG），快速查询「当前模型变更会影响哪些下游节点」。
	// 依靠元数据 link 字段区分依赖类型：ref、source、from。
	EdgeDependsOn EdgeKind = "depends_on"

	// EdgeUsesEnv 用于关联K8s工作负载资源或Docker镜像构建阶段，与其运行时依赖的环境变量配置键节点（KindConfigKey）。
	// 关联方向：容器实例 → 环境变量配置键。
	// 环境变量节点ID 固定格式：`cfg::env::<变量名>`，该规则与 Go、Python、Node 等语言解析器读取环境变量（如 os.Getenv）生成的节点ID 保持一致。
	// 依托统一节点ID，可自动打通**基础设施侧变量声明**与**代码侧变量读取**的关联。
	// 该关系由配置文件静态解析得出，置信等级为 ast_resolved。
	EdgeUsesEnv EdgeKind = "uses_env"

	// EdgeSimilarTo 用于关联内容高度相似的两个函数/方法节点，标识代码克隆/重复代码。
	// 该关联边由全局代码克隆检测流程生成：
	// 索引阶段会为每个函数体生成 64 位 MinHash 特征签名并存入节点元数据 clone_sig；
	// 再通过局部敏感哈希（LSH）筛选候选相似代码对，最后结合雅卡尔相似度阈值过滤，保留真正的重复代码。
	//
	// 该关联为双向对称关系，会同时生成 fA→fB 与 fB→fA 两条记录，
	// 只需遍历单侧出边即可查询目标代码的所有相似副本。
	// 元数据 similarity 存储雅卡尔相似度分值（取值范围 0~1），置信度与该分值保持一致。
	//
	// 此关系基于标准化代码词元做统计推断得出，置信等级为 ast_inferred，并非代码结构层面的客观事实。
	// 可结合死代码分析，识别「有效代码的冗余副本」：即本身无任何调用方、但与正常业务函数高度相似的重复代码。
	EdgeSimilarTo EdgeKind = "similar_to"

	// EdgeSemanticallyRelated 用于关联语义上存在关联的函数/方法节点，二者并非近似重复的克隆代码。
	// EdgeSimilarTo 仅识别代码词元高度重合的重复代码，而本关联边在克隆检测完成后，通过**图谱扩散平滑**算法生成：
	// 遍历相似代码图谱，若节点 A、C 存在共同相似节点 B，则结合 similarity(A,B) 与 similarity(B,C) 计算扩散相似度。
	// 该关系用于挖掘传递关联：A 与 B 相似、B 与 C 相似，则判定 A 与 C 存在语义关联；
	// 可找出直接雅卡尔相似度未达到克隆阈值、但具备间接关联的代码对。
	// 该关联为双向对称关系，会同时生成 fA→fB、fB→fA 两条记录，仅遍历单侧出边即可查询所有关联节点。
	// 元数据 similarity 存储扩散后的相似度分值（取值 0~1），置信度与分值保持一致。
	// 置信等级为 ast_inferred：该关系基于标准化代码词元做统计推算，并经过相似图谱平滑处理，并非代码原生结构关系。
	// 若两个节点已存在直接的 EdgeSimilarTo 关联，则不会重复生成本关联边，两类关联边界定清晰、互不重叠。
	EdgeSemanticallyRelated EdgeKind = "semantically_related"

	// EdgeCoChange 用于关联存在**逻辑耦合**的文件节点（KindFile），
	// 依据 Git 提交历史判定：多个文件频繁在同一次提交中被修改。
	// 该关联可以发现代码导入图无法识别的隐性关联：
	// 接口处理器与对应测试代码、数据结构体与配套序列化器、数据表结构与迁移脚本等，
	// 即便代码之间没有互相导入依赖，也能识别出彼此的耦合关系。
	// 由代码协同变更补充分析流程生成，支持主动执行命令或工具按需延迟分析：
	// 系统解析 `git log --name-only` 提交日志，统计文件同提交出现的频次，结合余弦关联算法计算关联强度。
	// 该关联为双向对称关系，会同时生成 fA→fB、fB→fA 两条记录，仅遍历单侧出边即可查询所有协同变更文件。
	// 元数据说明：count 字段记录两个文件共同被修改的提交次数；score 字段（及置信度）存储关联强度，取值范围 0~1。
	// 置信等级为 ast_inferred：该关系基于 Git 历史数据统计推断得出，并非代码本身的结构化固有关系。
	EdgeCoChange EdgeKind = "co_change"

	// EdgeCrossRepoCalls 跨代码仓库专用关联边，由解析器的跨仓库关系检测流程生成。
	// 当调用、实现、继承这类基础关联边的两端节点分属不同代码仓库时，
	// 系统会在保留原基础关联边的同时，额外生成对应跨仓库类型的平行关联边，
	// 并将原基础边的 CrossRepo 标记置为开启。
	// 该细分类型可单独遍历跨仓库调用、类继承拓扑，无需逐个判断节点所属仓库前缀来区分边界。
	// 关联边的起止节点、文件路径、行号、解析来源、置信度等属性均与原基础边保持一致，
	// 解析等级同步继承：LSP 确认的调用关系沿用 lsp_resolved，代码结构层面的实现/继承沿用 ast_resolved。
	// 该生成逻辑具备幂等性：新增关联边时会根据标识自动去重；同时支持增量索引，
	// 清理文件时会双向移除对应节点的所有关联边，确保两端文件重新索引后，不会残留无效的跨仓库关联数据。
	EdgeCrossRepoCalls EdgeKind = "cross_repo_calls"

	// EdgeCrossRepoImplements  跨仓库实现关联边
	EdgeCrossRepoImplements EdgeKind = "cross_repo_implements"

	// EdgeCrossRepoExtends     跨仓库继承关联边
	EdgeCrossRepoExtends EdgeKind = "cross_repo_extends"
)
