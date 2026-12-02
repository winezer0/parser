# Java value-flow implementation notes

Unknown calls can mutate syntax-proven array allocations and declared array parameters. The full-flow walker reuses the shared location-effect emitter to weakly write possible receiver and argument values into each actual array argument, recording an opaque-output candidate and a located diagnostic. Reaching writes are visible to later whole-array and element reads; earlier reads and distinct local arrays remain separate. Array parameters retain possible aliasing because callers can pass the same array. Unknown write ranges and call execution are not treated as proven.

## 2026-12-02 反射证据

- 反射识别读取实际查找接收者 AST，不再搜索整个调用文本。源码同名方法经共享 `PreferSourceCall` 校验后保留普通调用；实参中的查找表达式不代表外层反射调用。共享职责见 [dynamicdispatch](../../modelutils/dynamicdispatch/README.md)。
