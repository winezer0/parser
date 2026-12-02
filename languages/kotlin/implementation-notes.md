# Kotlin value-flow implementation notes

The full-flow walker treats array-shaped parameter types and constructor-shaped local declarations as possible mutable objects. Calls weakly write possible receiver and argument values into each selected actual argument with an opaque-output candidate and a located diagnostic. The shared location state carries possible writes to later whole-object and indexed reads, including known aliases; prior reads and independent local objects remain separate. Caller-supplied parameters retain possible aliasing. Array-shaped names are not proof of standard-library identity, write execution, or affected range.

## 2026-12-02 反射证据

- 反射识别读取实际查找接收者 AST，不再搜索整个调用文本。源码同名方法经共享 `PreferSourceCall` 校验后保留普通调用；实参中的查找表达式不代表外层反射调用。共享职责见 [dynamicdispatch](../../modelutils/dynamicdispatch/README.md)。
- 初始单行探针存在不完整语法，已改为合法多行 fixture，并要求词法快照完整；不以无效样例作为修复证据。
