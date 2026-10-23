# C# 框架事实

负责 ASP.NET 控制器、Minimal API、Azure HTTP trigger 和 EF Core 单文件事实。`Handler` 接收根包提供的声明归属与容器查询；依赖方向为 `csharp → framework → basetypes/tsemitter`，不反向依赖语言根包。

框架识别不选择词法声明，不负责跨文件解析。C1 仅迁移现有行为；路由参数已封装，其他既有结构限制仍需审计收口。
