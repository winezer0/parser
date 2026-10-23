# Java 词法事实

`Build(root, source)` 将实际 Java grammar 转为共享 `LexicalSnapshot`。本包仅依赖语法、Tree-sitter 与公共词法模型，不依赖 Java 根包、resolver 或存储。

value、type、method 名字空间独立；记录真实声明位置、重载集合、初始化与作用域。导入仅记录名字占用，路径身份继续由 `ImportBindingFact` 提供。lambda 捕获按创建位置检查初始化；字段默认初始化与局部初始化分开处理。

支持普通及增强 for、资源、catch、lambda、内部类，以及 instanceof 的 if/短路/提前退出流作用域。record/switch 模式、循环及三元表达式中的模式流暂以不完整快照和诊断处理，查询保留 unknown。继承边界依赖后续成员分析，不凭名字猜测。

独立测试复用 `vulndemo/others/builtin-binding/java/matrix.json` 的 52 个预期，并验证 codec、复制隔离和确定性。运行 `go test ./parser/languages/java/lexical -race -cover`。
