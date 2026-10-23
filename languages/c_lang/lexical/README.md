# C 词法事实生产器

公开入口为 `Build(root, source) *basetypes.LexicalSnapshot`。普通标识符、tag、label、aggregate member 使用共享名字空间，保留精确 declaration 与 visibility / initialization 位置。

生产器处理顺序声明、initializer、多 declarator、函数和原型参数、块与 for 作用域；宏与条件编译保持未知。`DeclaratorIdentifier` / `DeclaratorIsFunction` 只提供 declarator 语法分析，供根包复用，不选择图目标。

依赖仅指向共享事实、共享查询基础层与 Tree-sitter。消费者必须使用 extraction-local `LexicalIndex`，再按选中 declaration token 投影语法。
