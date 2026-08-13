@../AGENTS.common.md

# parser 专用规范

1. Tree-sitter 相关代码必须启用 CGO，工具链可执行文件目录为 `C:\mingw64\bin`。
2. 节点和边类型必须使用 `basetypes` 的预定义常量，禁止硬编码字符串字面量。
3. 所有关联边的目标必须使用 `ToNode` 结构体存储，禁止直接拼接生成 `To` 字段，必须由 `ToNode` 统一生成。
