# C# value-flow implementation notes

Unknown calls can mutate syntax-proven array allocations and declared array parameters. The full-flow walker uses the shared location-effect emitter to weakly write possible input and receiver values into each actual array argument, recording an opaque-output candidate and a located diagnostic. Later whole-array and element reads include the reaching content; earlier reads and distinct local allocations remain separate. Array parameters retain a possible-alias group because callers may pass the same object. This does not prove that a call writes, which range is changed, or that arbitrary objects and array-like types are arrays.

## 2026-12-02 反射证据

- 反射识别读取实际查找接收者 AST，不再搜索整个调用文本。源码同名方法经共享 `PreferSourceCall` 校验后保留普通调用；实参中的查找表达式不代表外层反射调用。共享职责见 [dynamicdispatch](../../modelutils/dynamicdispatch/README.md)。
