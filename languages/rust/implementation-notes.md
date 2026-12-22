# Rust 词法绑定实施记录

- `lexical` 子包负责语法事实生产，根包负责共享查询结果到图谱的精确投影。未按文件数量拆分领域职责。
- let 使用有序事实保存同一作用域内多次声明；嵌套函数复制可见 item 身份，隔离外部局部变量与泛型，模块独立建立查找边界。
- 闭包与函数所有者使用源码跨度精确关联，捕获只接受真实值引用及共享查询选中的外部声明。局部闭包调用由选中声明的 initializer 精确投影，禁止名字回退。
- 方法形状保留既有包含 self 的参数契约，因此点调用 arity 与显式实参位置均偏移一个 self 槽位；关联路径调用不偏移。
- 宏、glob、复杂模式及不能证明种类的导入模式使用显式未知边界。类型参数占位不等同同名具体类型；歧义字段和源类型不采用最后写入候选。
- 旧文件级类型环境、别名选择表和按名字选择 arity 的路径已移除。值传播保留独立职责，但声明身份必须来自共享查询。

## 2026-11-13 Assignment reaching definitions

- Definite identifier writes use distinct source-positioned value nodes. Reads and call arguments consume the preceding definition before a new assignment is published; earlier reads keep their original edges. This removes the false path through a replaced future in `async_task_overwrite`.
- Nested blocks propagate writes to existing outer lexical slots while keeping local declarations and shadowing isolated. Conditional and loop writes preserve alternatives; an initialized lexical slot remains bound, while deferred execution boundaries remain unknown.
- Unit regressions cover sequential and same-line overwrites, earlier reads, call arguments, nested blocks, shadowing and conditional/loop writes in base, combined and full-only extraction modes. Shared async fixtures remain in `vulndemo`; CodeIndex, MGSAST adapter and WebUI retain independent integration assertions.
- CodeIndex Rust extractor revision 69 rejects persisted graphs with the previous merged write identities. This is bounded syntactic reaching-definition handling, not a complete control-flow SSA model.
- Acceptance: all Rust parser/lexical package tests passed (451 parent/subtest events), as did the Memory/SQLite value-flow baseline and the MGSAST adapter/WebUI matrices across all 11 existing languages. No integration test or fixture was removed; the former assignment-node reuse assertion was replaced with definition and read-order assertions. Parser `go vet` and whitespace checks passed. Full workspace retesting remains outside this targeted increment.

## 2026-12-02 函数值目标证据

- 删除按 fp、callback 或 _fn 等变量拼写识别函数指针的启发式；不可变函数值及稳定别名通过 `CallableDeclaration` 选择实际函数／闭包，未知或可变值保持未确认。
- 仅删除启发式仍会被文件端点回退误提升为同名函数，现已统一检查词法占位。Parser 与 Resolver 共用声明身份，详见 [dynamicdispatch](../../modelutils/dynamicdispatch/README.md)。


## 2026-12-22 - Cargo target context

- ParserContext now carries the selected Cargo target name, stable target identity, ownership state, and the package library identity. Rust nodes persist these fields as metadata; `PkgName` uses the resolved crate name when a target is proven.
- Rust `crate`, `self`, and `super` import hints resolve within the current target; imports through the library crate name resolve to the library target. Ambiguous or unknown files retain conservative fallback naming and do not receive a guessed target identity.
- Targeted acceptance: `go test ./basetypes ./tsemitter ./languages/rust` passed (1,840 test events). No full workspace or race run was performed.
