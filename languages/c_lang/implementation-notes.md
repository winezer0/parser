# C 词法绑定实施说明

## 职责与依赖

`lexical.Build(root, source)` 只生成共享词法事实，依赖方向为 C 入口 → C 词法生产器 → basetypes / shared lexical。生产器不查询图谱，不依赖索引器。入口通过共享 `Prepare` 创建唯一名字查询权威。

根包保留 C declarator 类型形状、字段派发、调用与值流投影。`declaration_projection.go` 将共享查询选中的精确名字 token 映射到原始类型、declarator 和参数语法；按 callable 保存的声明列表只用于建立局部节点，不选择同名声明。

## 语义决策

- 普通标识符使用默认空名字空间，函数、变量、typedef、枚举常量共同参与遮蔽；tag、label、member 分别隔离。
- 普通声明在完整 declarator 结束后可见，早于 initializer；枚举常量在完整 defining enumerator 结束后可见。参数原型作用域与函数定义作用域独立。
- 函数原型与定义保留独立节点，原型标记 `MetaPrototype`。跨文件原型到实现的关联由索引器处理，不由语言生产器猜测。
- 函数、参数、类型和成员保存精确 declaration token。函数体按此 token 关联图节点，不使用同一行的顺序或同名回退。
- Calls 与 ArgOf / ReturnsTo 共用 callee 选择、真实 caller ID 和 callsite 行列；返回调用保留 `MetaReturnsToCall`。
- 指针或成员调用保留基础词法槽位与 unresolved 关系。即使存在同名源函数，也不把变量或参数升级为直接函数调用。
- 重名 tag 尚未使用 canonical type ID 派发时，同名字段或拥有者歧义返回未知，不依赖遍历顺序。

## 保守边界

不执行预处理器、宏展开或条件编译。宏名字为 unknown；条件编译区域内的声明与受影响作用域保守未知。函数指针值目标、复杂间接调用和无法证明的类型派发保持 unresolved。头文件与实现之间的导入、链接与生命周期证明属于索引器。

无 initializer 的自动变量没有确定初始化证据；静态存储变量具有零初始化证据。类型注解的语法投影与运行时值是否初始化分开处理。

## 验证

单元测试覆盖真实 C 语法中的声明点、initializer 自遮蔽、多 declarator、原型参数、for / block 生命周期、独立名字空间、预处理未知、精确 token、同一行 callable 的结构参数与结果以及歧义字段。跨文件 fixture 与双存储生命周期由索引器测试维护。
