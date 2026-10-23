# Java 框架事实

负责 Spring 路由与配置、环境变量读取、PubSub、JPA ORM、React Native 以及基于明确类型证据的 HTTP 调用分类。

公开入口为 `EmitRoutes`、`EmitPubSub`、`EmitConfigKeys`、`EmitSpringConfigReads`、`EmitORM`、`NativeModuleNames`、`EmitFabricManagers` 和 `ClassifyCall`。调用归属由根包提供 AST 声明 ID 映射或位置查询；本包不依赖 Java 根包、词法实现或存储。

`ClassifyCall` 复用 `basetypes.FlowSemanticFact`，避免维护第二种同义分类结构。源码行号使用公共的 `srcutils.LineAt`。框架事实仍由原流水线阶段调用，不在本包进行跨文件匹配。

Temporal 暂留根包，待词法消费者迁移时一并移除其对旧 `typeEnv` 和延迟调用结构的依赖。
