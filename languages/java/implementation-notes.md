# Java value-flow implementation notes

Unknown calls can mutate syntax-proven array allocations and declared array parameters. The full-flow walker reuses the shared location-effect emitter to weakly write possible receiver and argument values into each actual array argument, recording an opaque-output candidate and a located diagnostic. Reaching writes are visible to later whole-array and element reads; earlier reads and distinct local arrays remain separate. Array parameters retain possible aliasing because callers can pass the same array. Unknown write ranges and call execution are not treated as proven.

## 2026-12-02 反射证据

- 反射识别读取实际查找接收者 AST，不再搜索整个调用文本。源码同名方法经共享 `PreferSourceCall` 校验后保留普通调用；实参中的查找表达式不代表外层反射调用。共享职责见 [dynamicdispatch](../../modelutils/dynamicdispatch/README.md)。

## 2026-12-29 Possible receiver-return aliases

- Evaluate an invocation's receiver and arguments before its outer effects. Cache a distinct result object by AST identity and join only a possible compatible receiver alias through shared LocationValues.BindPossibleObject. Reference assignments reuse this identity; explicitly incompatible declared types keep ordinary opaque flow without inventing alias equality.
- Possible joins and writes retain candidate provenance and prior content; an opaque result does not prove that a method returns this. Partial StringBuilder writes, returned receivers, chains and aliases reach later toString results, while distinct allocations and pre-write snapshots remain isolated in native Memory/SQLite public QueryFlowPaths tests.
- Unknown inherited members can shadow a prelude type. The original Servlet fixture retains that valid lexical uncertainty; adding a Controller acceptance case does not remove the Servlet from the scan or claim its unresolved Runtime target is fixed. No member-name whitelist or compiler-grade alias analysis is introduced. Full Java package coverage is 91.9%; shared and consumer validation is recorded in the parent module notes.

## 2026-12-29 - Variadic prefixes, distinct call results and observed path conversions

- Distinguish nested result locals by the complete invocation byte span. Coincident start line/column cannot identify factory values with different return types. Remove the owner-name fallback for an unknown method invocation receiver; explicit factory identity is not explicit result-type evidence.
- Existing full-only binding tests retain exact source/result ownership and now assert distinct synthetic names. Native Paths.get -> Path.toAbsolutePath -> Path.toUri -> URI.toURL checks prove type transitions and all four content dependencies; CustomPath and wrong arity remain negative controls. Overall Java package coverage is 91.8%.

## 2026-12-29 - Actual returned parameter slot

- Cross-file StringBuilder identity helpers exposed a producer defect: the parameter-to-callable ValueFlow existed, but Java discarded ReturnFact.Position during base materialization and omitted the slot in full-only return emission. The resolver correctly refused to treat an unslotted content relation as an actual returned parameter. Changing consumer alias matching alone did not repair the native reproduction.
- Preserve the zero-based return position from the base fact and emit Java's slot zero for full-flow returned expressions. Ordinary assignments remain unslotted; no cross-file inference or new AST pass belongs in parser. Base/full/full-only regression checks the actual parameter, callable, file, line, byte column and slot. Full Java tests pass at 91.8% statement coverage; scoped vet passes. Native backend, incremental and candidate-proof acceptance is recorded in CodeIndex notes.
- Parser contract 147 and Java extractor 70 reject earlier stored facts through the existing analysis contract. No catalog or schema change. These return dependencies are inputs to conservative alias analysis, not a general proof of reference equality.

## 2026-12-29 - Canonical parameter identities inside receiver metadata

- seedParams rebuilt parameter IDs without package/qualified-name fields. Unlike edge endpoints, IDs embedded in call receiver metadata were not repaired later, so packaged File parameters lost their receiver-to-result content chain. Extract the existing declaration matcher into javaDeclarationGraphNode and share it with lexical binding and parameter seeding. A missing emitted declaration stays unknown instead of acquiring a fabricated resolved ID.
- Exact base/full regressions cover repeated names, varargs and typed/inferred block-body lambda parameters; all receiver IDs refer to actual emitted app-package declarations. File conversion Memory/SQLite lifecycle and full Commons CLI tests pass downstream. Complete Java coverage is 91.8%; related race/vet pass. Parser 148 / Java 71 invalidate previous facts. General inherited-name uncertainty remains unchanged and has a native dual-store/reopen regression; source homonyms are not forced to standard-library targets.
