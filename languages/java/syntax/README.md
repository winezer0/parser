# Java 声明语法读取

集中维护已有 Java 声明、类型名称、修饰符、注解、源码文档和导入拼写的 AST 读取规则。根包及后续声明、框架、词法适配包复用本包，不反向依赖 Java 根包。

本包只读取语法；不裁决名字绑定、继承、重载或调用目标。当前从 Java 根包抽取已有行为，内联测试使用实际 Java grammar 验证公开入口。

声明形状入口包括 `FormalParameters`、`ParameterName`、`ParameterDeclaredType`、`ReturnTypeRaw`、`ParentClass` 和 `Annotations`；统一保留数组维度、可变参数及原始注解参数。`Walk` 提供可剪枝的具名节点遍历，`IsFunctionDeclaration` 统一方法和构造器边界判断。
