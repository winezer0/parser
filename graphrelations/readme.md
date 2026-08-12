`graphrelations` 可以定位为：解析结果完成后，对通用 Node/Edge 关系进行构建、投影和规范化的关系层。

推荐分层：

```text
languages/*
    识别框架语法和路由事实
        ↓
basetypes
    Node、Edge、Contract、常量
        ↓
graphrelations
    派生和规范化图关系
        ↓
codeindex / mgsast
    存储、查询、审计
```

`graphrelations` 适合放：

- `Provides → RouteDispatches` 派生；
- Contract 与代码节点绑定；
- 路由、消息、配置等关系投影；
- 边方向统一；
- 派生边去重；
- 关系来源和置信度继承；
- 通用图关系校验。

不适合放：

- Gin、Spring、Flask 等框架正则；
- AST 遍历；
- 语言语法判断；
- 数据库存储；
- MCP 查询；
- 审计业务逻辑。

例如：

```go
graphrelations.DeriveRouteDispatches(result)
```

输入：

```text
handler ── Provides ──> route
```

输出：

```text
handler ── Provides ──> route
route ── RouteDispatches ──> handler
```

与 `langutils` 的区别：

```text
langutils = 语言解析过程中的通用辅助工具
graphrel   = 解析完成后的通用图关系处理
```

因此，如果后续要从 `basetypes` 中移出 `route_dispatch.go`，`parser/graphrel` 比 `parser/languages/langutils` 更合适。
