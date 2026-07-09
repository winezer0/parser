package basetypes

type NodeKind string

const (
	KindFile      NodeKind = "file"
	KindPackage   NodeKind = "package"
	KindFunction  NodeKind = "function"
	KindMethod    NodeKind = "method"
	KindType      NodeKind = "type"
	KindInterface NodeKind = "interface"
	KindVariable  NodeKind = "variable"
	KindImport    NodeKind = "import"
	KindGRPC      NodeKind = "grpc"
	KindContract  NodeKind = "contract"

	// KindField 表示结构体字段、类属性或记录字段，
	// 也就是所有可以通过 `所属对象.字段名` 形式访问的成员。
	// 节点ID 命名规则：<文件>::<所属对象>.<字段名>。
	// EdgeMemberOf 关联边用于将字段与其所属类型进行绑定。
	// 为保证向后兼容，原本就把类属性归类为 KindVariable 的语言（TypeScript、PHP）仍沿用原有逻辑；
	// KindField 专门用于这类语言：Go、Rust、Java、C#，
	// 这些语言此前仅会基于字段生成类型引用关联边。
	KindField NodeKind = "field"
	// Coverage kinds: 代码覆盖率相关节点类型：
	// 每类节点的生成开关，都由配置文件
	// .gortex.yaml 中 index.coverage.<domain>.enabled 按领域单独控制。
	// 解析器会在首次使用某节点类型时完成注册；该注册机制规则宽松
	//（合法节点集合允许所有已定义类型）。因此若某个领域未开启对应开关，
	// 系统只会不生成该类型节点，不会导致代码信息提取流程中断报错。

	// KindParam 代表单个函数/方法的形参。
	//// 节点ID 格式约定：<函数ID>#param:<参数名>。
	//// EdgeParamOf 关联边用于将形参节点关联到其所属函数；
	//// EdgeTypedAs 关联边用于绑定形参与其声明的类型。
	//// 仅当配置项 index.function_shape.enabled 开启时，才会生成该类节点。
	KindParam NodeKind = "param"

	// KindClosure // KindClosure 表示定义在外部函数内部的匿名函数 / lambda 表达式。
	//// 节点ID 格式约定：<文件>::<外部函数>#closure@<行号>。
	//// 闭包内部的调用、读取、赋值操作，都会归属到该闭包节点，而非其外层函数。
	//// EdgeMemberOf 关联边指向该闭包所属的外层函数。
	//// EdgeCaptures 关联边用于列出闭包所捕获的外部变量。
	KindClosure NodeKind = "closure"

	// KindLocal 表示**函数内局部变量**，即在函数体中通过 `x := …`、`var x = …`、
	//// range 子句、类型分支、for 循环初始化子句声明的变量。
	//// 节点ID 格式约定：<所属对象ID>#local:<变量名>@+<相对起始行偏移量>。
	//// 前缀 `+` 代表该数值为相对行偏移，这样即使外层函数整体位置发生变动，ID 仍能保持稳定。
	//// EdgeMemberOf 关联边将局部变量绑定到其所属的函数或方法。
	//// 依据 shouldIndexForSearch 规则，KindLocal 类型节点不会纳入 BM25 检索索引；
	//// 若把所有函数里的 err、data、n、i 这类通用变量都加入索引，会造成名称查询结果泛滥。
	//// 数据流分析（flow_between、taint_paths 等模块）会遍历指向该类节点的
	//// EdgeValueFlow、EdgeArgOf、EdgeReturnsTo 关系边。如需获取局部变量，
	//// 调用方可通过节点类型单独筛选查询。
	KindLocal NodeKind = "local"

	// KindBuiltin 表示语言内置对象，即属于语言本身自带的函数、类型或常量，
	//// 并非在任何被索引的源码文件中定义。
	//// 节点ID 命名规则：内置函数格式为 builtin::<语言>::<名称>，
	//// 示例：builtin::go::append、builtin::py::len；
	//// 内置类型格式为 builtin::<语言>::type::<名称>，
	//// 示例：builtin::go::type::string。
	//// 元数据 Meta.builtin_kind 的取值范围为 func、type、const。
	//// 该类型节点不会加入 BM25 检索索引，否则 string、int、append 这类通用内置名称
	//// 会导致检索结果大量冗余。
	//// 但它支持常规图查询，例如执行 find_usages(builtin::go::type::float64)
	//// 可查询代码库中所有 float64 类型的变量。这类查询也是类型偏移分析、数据流分析的核心能力。
	KindBuiltin NodeKind = "builtin"

	// KindConstant 用于区分常量、iota、顶层不可变绑定以及各语言特有的常量声明，
	//// 将这类节点从原有的 KindVariable（变量类型）中拆分出来。
	//// 已有变量类型节点会在下次索引时重新归类，节点 ID 保持不变。
	KindConstant NodeKind = "constant"

	// KindEnumMember 表示枚举类型中的单个成员。
	// 节点ID 格式约定：<文件>::<枚举类型>.<成员名>。
	// EdgeMemberOf 关联边指向所属的枚举类型节点。
	KindEnumMember NodeKind = "enum_member"

	// KindGenericParam 表示函数或类型中声明的类型参数（泛型参数）。
	// 节点ID 格式约定：<所属对象ID>#tparam:<参数名>。
	KindGenericParam NodeKind = "generic_param"

	// KindConfigKey represents a configuration key — env var, viper
	// path, CLI flag, struct-tag-driven field, or k8s ConfigMap entry.
	// ID convention: `cfg::<source>::<dotted.path>`. Source ∈
	// env|viper|flags|k8s_cm|k8s_secret|struct_tag.

	// KindModule 代表外部依赖模块，由（生态系统、名称、版本）三元组唯一标识。
	// 被多个导入该模块的文件共享使用。
	// 节点ID 格式约定：module::<生态系统>:<模块名>@<版本号>。
	// 支持的生态系统：go、npm、pypi、cargo、maven、composer、gem、hex、nuget。
	KindModule NodeKind = "module"

	// KindTable 代表数据库表。
	// 节点ID 格式约定：db::<数据库方言>::<模式名>.<表名>。
	// 数据源优先级：数据库迁移脚本、ORM 模型、字符串形式的 SQL 语句。
	KindTable NodeKind = "table"

	// KindColumn 代表数据库表字段。
	// 节点ID 格式约定：db::<数据库方言>::<模式名>.<表名>.<字段名>。
	// EdgeMemberOf 关联边指向其所属的数据表。
	KindColumn NodeKind = "column"

	// KindConfigKey 代表配置项键名，包括环境变量、Viper 配置路径、命令行参数、
	// 结构体标签映射字段、K8s 配置项条目等。
	// 节点ID 格式约定：cfg::<来源>::<层级路径>。
	// 来源取值范围：env、viper、flags、k8s_cm、k8s_secret、struct_tag。
	KindConfigKey NodeKind = "config_key"

	// KindFlag 表示功能开关/灰度实验标识。
	// 节点ID 格式约定：flag::<服务商>::<名称>。
	// 服务商取值：growthbook、launchdarkly、unleash、internal、env。
	KindFlag NodeKind = "flag"

	// KindEvent 表示代码中输出的日志、指标、调用链片段、全链路追踪名称，
	// 也可代表消息队列的主题、通道或订阅主题。
	// 观测类事件ID格式：event::<类型>::<名称>；
	// 消息订阅类主题ID格式：event::pubsub::<传输组件>::<名称>。
	// 元数据 event_kind 取值：log、metric、trace、span、pubsub。
	// 若为消息订阅事件，元数据 transport 取值：nats、kafka、rabbitmq、redis、
	// socketio、eventemitter、unknown。消息发布方通过 EdgeEmits 关联边绑定，
	// 订阅方通过 EdgeListensOn 关联边绑定。
	KindEvent NodeKind = "event"

	// KindMigration 表示数据库迁移单元。
	// 节点ID 格式约定：migration::<数据库方言>::<编号>。
	// 该节点会记录其创建的数据表与字段，同时关联它所引用的数据库对象。
	KindMigration NodeKind = "migration"

	// KindFixture 表示测试数据文件或基准校验文件。
	// 节点ID 格式约定：fixture::<文件路径>。
	// 测试函数通过 EdgeReferences 关联边引用该类文件。
	KindFixture NodeKind = "fixture"

	// KindTodo 代表代码中的 TODO、FIXME、HACK、XXX、NOTE 这类注释标记。
	// 节点ID 格式约定：todo::<文件路径>:<行号>。
	// 元数据中会记录标记类型、负责人、截止时间、关联工单以及截取后的注释内容。
	KindTodo NodeKind = "todo"

	// KindTeam 代表代码归属配置（CODEOWNERS）中的团队或个人。
	// 节点ID 格式约定：team::<名称>。
	// 元数据 kind 字段取值为 team 或 person，用于区分团队与个人。
	KindTeam NodeKind = "team"

	// KindRelease 代表版本标签/版本分界点。
	// 节点ID 格式约定：release::<标签名>。
	// 该类型大多用作查询过滤条件（对应节点元数据 added_in），一般不作为关系边的端点。
	KindRelease NodeKind = "release"

	// KindLicense 表示 SPDX 许可证标识。
	// 节点ID 格式约定：license::<SPDX标识>。
	// 文件通过 EdgeLicensedAs 关联边绑定对应的许可证。
	KindLicense NodeKind = "license"

	// KindString 表示需要重点追踪、跨接口使用的字符串字面量，
	// 例如 Datadog、Prometheus 指标名称，errors.New / fmt.Errorf 错误信息，
	// 原生 HTTP 路由路径，后续还会支持 HTML 类名与 ID。
	// 节点ID 格式约定：string::<使用场景>::<字符串内容或哈希值>。
	// 场景取值包含 metric、error_msg、route、html_class、html_id 等。
	// EdgeEmits 关联边将所属函数/方法与该字符串节点绑定，逻辑与 KindEvent 保持一致。
	// 针对多仓库场景：applyRepoPrefix 会为所有节点ID 追加仓库标识前缀，
	// 避免不同仓库中相同字符串造成 ID 冲突。
	KindString NodeKind = "string"

	// KindResource 表示 Kubernetes 清单中的资源对象，
	// 包括部署、服务、配置字典、密钥、路由、定时任务、有状态副本集、守护进程集、
	// 任务、副本集、服务账号、角色、角色绑定、集群角色、集群角色绑定、命名空间、
	// 持久化卷、持久化卷申请等。
	// 节点ID 格式约定：k8s::<资源类型>::<命名空间>::<资源名称>；
	// 若清单中未声明命名空间，则默认使用下划线 `_` 填充。
	// 元数据包含接口版本、命名空间以及截取后的标签信息。
	// 该类数据由 YAML 解析器提取，解析依据为清单里的 apiVersion 和 kind 字段。
	KindResource NodeKind = "resource"

	// KindKustomization 代表 Kustomize 叠加层，代码仓库中每个 kustomization.yaml / kustomization.yml 文件
	// 都会对应一个该类型节点。
	// 节点ID 格式约定：kustomize::<目录路径>，路径为该配置文件相对于仓库根目录的目录地址。
	// 资源、基础配置、组件和补丁文件通过关联边建立关系：
	// 使用 EdgeDependsOn 描述叠加层依赖基础配置，使用 EdgeReferences 描述叠加层引用资源文件。
	KindKustomization NodeKind = "kustomization"

	// KindImage 代表容器镜像或位图/矢量图片资源，通过ID前缀和元数据进行区分。
	// 容器镜像取自 Dockerfile 的 FROM 指令（外部基础镜像或多阶段构建阶段）以及 Kubernetes 容器配置；
	// 图片资源则由多模态解析器读取图片文件生成。
	// 节点ID 格式约定：
	//   外部/镜像仓库镜像：image::<镜像名>:<标签>，标签省略时默认为 latest
	//   Dockerfile 构建阶段镜像：image::stage::<文件路径>::<阶段名称>
	//   图片资源文件：image::asset::<文件路径>
	// 容器镜像的元数据包含镜像仓库、摘要、运行平台；
	// 图片资源文件的元数据包含格式、宽、高、文件大小、哈希值，同时标记 asset_kind 为 image。
	KindImage NodeKind = "image"

	// KindArtifact 表示在 .gortex.yaml 配置的 artifacts 清单中定义的非代码类知识文件，
	// 包括数据库架构文件（SQL、Prisma、dbt）、接口规范文件（OpenAPI、GraphQL、protobuf）、
	// 基础设施配置文件（Terraform、Kustomize、Helm）以及架构设计文档（ADR 格式 Markdown 文件）。
	// 节点ID 格式约定：artifact::<仓库相对路径>。
	// 元数据包含：artifact_kind（取值为 schema、api、infra、doc）、
	// content_hash（文件 SHA256 哈希值，用于判断文件是否更新）、文档标题和文件大小。
	// 该节点会通过 EdgeReferences 关联边，指向文件内提及的所有代码符号，
	// 便于相关工具联动查询代码对应的架构、接口与配置文件。
	KindArtifact NodeKind = "artifact"

	// KindDoc 表示文档文件（Markdown）中以标题划分的正文章节。
	// 节点名称为层级标题路径，例如 `README.md > 环境搭建 > 编译构建`。
	// 元数据 section_text 存储去除 Markdown 格式后的章节纯文本，
	// 该文本会录入 BM25 检索索引，保证文本检索能精准匹配对应章节。
	// 节点ID 格式约定：<文件路径>::doc:<标题路径别名>。
	// ID 由标题路径生成，而非行号，因此文件局部修改、增量重建索引时，章节ID 可保持稳定。
	// 所属文档文件通过 EdgeDefines 关联边绑定该章节节点。
	KindDoc NodeKind = "doc"

	// KindTopic 表示消息中间件的主题、订阅主体、通道或交换机，
	// 是 Kafka、RabbitMQ、NATS、Redis 发布订阅场景下，位于契约层的关联节点。
	// 节点ID 格式约定：topic::<中间件类型>::<名称>，
	// 中间件取值范围：kafka、rabbitmq、nats、redis。
	// 元数据记录中间件类型与原始的主题/通道/交换机名称。
	// 消息生产者通过 EdgeProducesTopic 关联边绑定该节点，
	// 消息消费者通过 EdgeConsumesTopic 关联边绑定该节点。
	// 跨服务事件流转为两段式链路：生产者 --produces_topic--> 主题节点 <--consumes_topic-- 消费者。
	// 该节点类型与 KindEvent 有所区别：二者均可解析发布订阅相关调用。
	// KindEvent 基于代码调用位置推断生成，偏向经验判断，适用于大范围查询代码中的发布行为；
	// KindTopic 由契约匹配器解析生成，属于抽象语法树解析完成后的结构化层级节点。
	KindTopic NodeKind = "topic"

	// KindMacro 表示 C/C++ 语言中通过 #define 定义的预处理宏，
	// 包含对象类宏（如 #define PI 3.14）和函数类宏（如 #define SQ(x) ((x)*(x))）。
	// 节点ID 格式约定：<文件路径>::<宏名称>。
	// 元数据 macro_kind 取值为 object 或 function；
	// 函数类宏还会在元数据中记录 params（参数名列表）与 replacement（宏替换文本）。
	// EdgeDefines 关联边指向定义该宏的源文件。
	// 函数类宏会通过 EdgeCalls 关联边，绑定其替换内容中调用的各类符号，
	// 以此还原宏展开后被隐藏的调用关系。例如代码里的 SQ(2) 会关联至该宏节点，
	// 再通过宏内部的调用关系继续追溯链路。
	KindMacro NodeKind = "macro"

	// KindAgent 表示多智能体协作会话中的在线编码智能体，
	// 它是可被查询的独立实体，区别于普通传输会话。
	// 节点ID 格式约定：agent::<唯一标识>。
	// 元数据包含：cursor（智能体当前聚焦的符号或文件）、运行状态、锁定路径、最后在线时间。
	// 智能体在线状态属于临时数据，仅存于内存注册表，不会持久化到代码图谱中。
	// 定义该节点类型，是为了让工具输出与查询筛选功能可正常识别、使用该实体。
	KindAgent NodeKind = "agent"

	// KindContractBridge 表示一组已完成匹配的契约对象，关联对应的服务提供方与消费方。
	// 适用对象包含 HTTP 路由、gRPC/Thrift 接口方法、发布订阅主题等。
	// 该节点可跨多个代码仓库统一标识一组契约关系。
	// 节点ID 格式约定：bridge::<契约唯一标识>，
	// 契约标识采用标准格式，例如 http::GET::/v1/users、grpc::Users::GetUser、topic::kafka::orders，
	// 仅凭该标识即可在全仓库范围内定位对应的契约桥接节点。
	// 元数据包含：契约类型、标准契约键、参与的仓库列表（已排序）、提供方数量、消费方数量及跨仓库标记。
	// EdgeBridges 关联边用于绑定该节点与所有参与的契约节点。
	// 契约桥接节点会在每次契约同步时重新生成，所有该类节点统一使用虚拟文件路径 contracts://bridges。
	// 系统可通过单次文件清理接口，一次性淘汰旧版本节点，再重新创建新节点。
	KindContractBridge NodeKind = "contract_bridge"
)
