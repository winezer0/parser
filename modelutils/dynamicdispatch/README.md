# parser/modelutils/dynamicdispatch

## 功能

维护 `DynamicCallFact` 的写入与读取、动态调用统计，以及源码调用证据的统一优先级。

- `PreferSourceCall` 校验语言适配器提供的源码目标或接收者证据，防止反射启发式覆盖普通源码方法。
- `SourceCallableValue` 按 `LexicalBindingFact.CallableDeclaration` 选择唯一函数或闭包，`CallableValueMatches` 为 Parser 和 CodeIndex 提供同一声明身份判定。
- 动态事实继续保留字面量、常量和未知键的区别。未知调用沿用有界候选，可靠证据用于收敛已知目标。

## 边界

语言适配器负责识别实际 AST 调用、回调参数和方法查找接收者，提供词法与类型证据。共享层消费结构化证据，语言语义由对应适配器解释。

`SourceCallEvidence` 仅用于当前提取过程。持久化沿用 `LexicalBindingFact.CallableDeclaration` 和 `DynamicCallFact`，Resolver 继续负责作用域过滤、候选预算和跨文件决策。跨文件匹配前仍需校验调用者与目标的文件、作用域和项目身份。

