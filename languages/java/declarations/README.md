# Java 声明发射

负责类型、接口、枚举、匿名类、方法、构造器、字段、局部变量及参数、返回类型、泛型约束和声明关系的图事实发射。

公开入口为每文件独立的 `Context`：`EmitDefinition` 处理声明查询，`EmitField` 和 `EmitLocalVariable` 处理变量查询。调用方初始化上下文中的映射；源码和 AST 的生命周期覆盖发射过程。

依赖方向为 Java 根包 → 本包 → `syntax`、公共声明能力、`tsemitter`。本包不依赖根包或框架包；类发射完成后通过 `OnClass` 回调交给组合根装配 ORM 事实。
