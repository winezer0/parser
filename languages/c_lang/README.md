# C 语言解析器

基于 Tree-sitter 提取 C 函数、原型、类型、字段、导入、调用及基础/完整值流，入口由统一 pipeline 调度。

## 词法绑定

入口调用 `lexical.Build` 与共享 `Prepare`，所有名字选择经过 extraction-local `LexicalIndex`。默认空名字空间包含函数、变量、typedef 与枚举常量；tag、label、member 独立。精确 declarator 声明点、参数原型作用域与顺序遮蔽由事实表达。

根包的 declaration projection 仅关联查询选中的精确 token 与 C 类型语法，不维护第二套最近声明选择器。函数原型和定义保持不同节点；函数、参数、类型、字段和局部节点保存精确声明身份。调用及参数/结果边保存统一 caller 与 callsite 行列。

## 主要职责

| 位置 | 职责 |
| --- | --- |
| `lexical/` | 作用域、名字空间和声明事实生产 |
| `handler.go` / `callable_identity.go` | 入口、节点及精确 callable 关联 |
| `declaration_projection.go` | 选中 declaration 的 declarator 类型投影 |
| `call_bindings.go` | 共享词法权威下的调用目标适配 |
| `function_shape.go` / `fields.go` | C 类型与参数/成员图谱 |
| `field_access.go` | 精确 receiver 声明与无歧义字段派发 |
| `dataflow*.go` | 声明身份驱动的基础和完整值流 |
| `dynamic_calls.go` | 动态符号查询证据 |

## 边界与验证

宏、条件编译、不能证明的函数指针目标和复杂派发保持 unknown / unresolved，不回退同名源函数。生产器不执行预处理器；头文件、链接与跨文件实现证明由索引器负责。详见 [implementation-notes.md](implementation-notes.md)。

运行完整语言测试：`go test ./parser/languages/c_lang/...`。单元测试使用孤立内联语法，跨文件 fixture 位于 `vulndemo/others/builtin-binding/c/lifecycle`。
