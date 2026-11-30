# parser stdlib review

## 状态

2026-11-30 按当前 `parser/langmeta/README.md` 复核 Go 与部分其他语言的 stdlib 元数据。本文件记录已检查和修正的条目，不代表完整标准库签名清单。

所有 `stdlib` / `externalapi` 返回值统一使用 `return_types`，按从 0 开始的槽位排列；单返回值也用列表。未声明表示返回类型未知。`return_type` 已从 schema 移除，严格加载器拒绝旧字段。

## 本轮修正

| 项目 | 修正 |
| --- | --- |
| `os/signal.Notify` | 最小参数数从 2 改为 1；可不传可变参数 `sig`。 |
| `database/sql.Rows.Scan` | 最小参数数从 1 改为 0；参数 `dest` 是可变参数。 |
| 已知返回签名 | 补充 `context.Background`、`http.Head`、`http.NewRequest` / `NewRequestWithContext`、`Client.Head`、`Rows.Next` / `Scan`、`Cmd.Output` / `CombinedOutput` 的返回槽位。 |
| `http.Request.URL` | 字段类型改为 `*net/url.URL`。 |
| 引用类型清单 | 为当前 symbol / field 和本轮返回签名中引用、但此前未登记的 Go 类型补充 `types` 项。 |

对应回归断言位于 `parser/langmeta/stdlib/symbols_test.go`；多返回值 inference 断言同步更新于 `parser/languages/golang/extractor_tenv_test.go`，区分已知的 `error` 槽位与 primary result 类型。验证命令在 `parser` 模块目录运行：`go test ./langmeta/stdlib ./langmeta/internal/metaconfig ./languages/golang`；结果 **1333 passed**。

## 跨语言固定返回签名

本轮只为现有条目补了契约明确、当前 `return_types` 槽位模型可表达的结果：C/POSIX 线程和 `system` 返回整数，C++ `system` 返回整数；C# 文件读取、SQL 命令、反射和反序列化 API；Java/Kotlin 进程与反射 API；Node.js 异步 `child_process` API；Python `os.system` 与 `subprocess`；Ruby `File` / `IO` 读取和写入；Rust `Command` / `Child` 进程 API。新增的对象类型同步登记在各语言 `types` 清单中。

不确定或不能安全映射为单一返回槽的条目继续留空：PHP shell 函数有联合或可空返回；Node.js 同步子进程结果受编码选项影响；Python `check_output` 受文本选项影响；Ruby 反序列化/解析函数返回动态值；C/C++ 指针结果暂不做接收类型推断；`exec*` 不返回的语义和已知 `void` 尚无独立 schema 状态。Rust `Child.kill` / `Child.wait` 归属修正为 `Child`，原条目错误地挂在 `Command` 下。

Dart、F#、Scala、Swift 当前没有精确 `symbols` 清单，未新增 API。跨语言断言和“继续未知”断言位于 `parser/langmeta/stdlib/symbols_test.go`。

本轮定向验证在 `parser` 模块运行 `go test ./langmeta/stdlib ./langmeta/internal/metaconfig`，两个包通过。

## 已排除的旧问题

- 返回值字段并存问题已过时：现在只支持 `return_types`。
- `Open`、`OpenFile`、`regexp.Compile`、`sql.Open`、`DB.QueryContext` 的多返回值类型已登记。
- 包前缀匹配按命名空间边界判断；例如 `fmt` 不会匹配 `fmtfoo`。
- `ReadAll` 的 `complete_returns: [0]` 表示字节结果槽位的内容关系；`error` 槽位不承载复制的内容，不需要列为 complete return。

## 暂缓的语义决策

- `fmt.Sprintf` 当前把所有实参建模为可能流入字符串结果，可能产生过度传播；本轮保留现状，后续需单独决定精度策略。
- `http.Head` / `Client.Head` 补齐响应与错误的返回类型，但暂不添加响应体内容模型。
- `tar.NewReader` / `gzip.NewReader` 的输入到读取缓冲区内容流，以及对应 Reader 的 `Read` 方法模型，本轮不扩展。
