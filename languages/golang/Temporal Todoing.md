# Temporal 模块修复进度

## 目标

将 Go Temporal 模块与参考版本（`参考代码/languages/golang_temporal.go` + `golang_temporal2.go`）对齐，修复全部 8 个确认
bug，补全 ~10 项功能缺口，扩展测试覆盖至 ~50 个用例。

## 文件结构

| 文件                     | 职责                                              | 预估最终行数 |
|------------------------|-------------------------------------------------|--------|
| `temporal.go`          | 核心检测函数（dispatch/register/handler/start/name 提取） | ≤350   |
| `temporal_meta.go`     | Meta 应用函数 + 参数名称提取                              | ≤350   |
| `temporal_register.go` | 注册相关函数（StructType/NameOverride/FuncReturnName）  | ≤200   |
| `temporal_trace.go`    | **新建** 环境变量追踪 + 变量回溯辅助函数                        | ≤400   |
| `imports.go`           | 导入别名解析（goWorkflowReceiverAlias）                 | ≤120   |

## 任务列表

- [x] **Task 1: 修复 temporal.go 核心检测函数**（8 处 bug 修正）
    - [x] 1.1 goTemporalRegisterKind — 修正 plural 逻辑，添加 RegisterActivities
    - [x] 1.2 goTemporalHandlerKind — 重写为检测 SetQueryHandler/GetSignalChannel/SetUpdateHandler
    - [x] 1.3 goTemporalHandlerName — 改为取第 2 个参数
    - [x] 1.4 goTemporalDispatchArg — 改为取第 2 个参数
    - [x] 1.5 goTemporalNameFromExpr — selector 返回 field 而非全串，添加 unary/call_expression
    - [x] 1.6 goTemporalSignalQueryOutKind — 添加 SignalExternalWorkflow(gate on workflow), namePos=4
    - [x] 1.7 goTemporalStartKind — ExecuteWorkflow→3, SignalWithStartWorkflow→6
    - [x] 1.8 applyGoTemporalRegisterMeta — 用 tempKind 派生 kind，用 tempName 替代 method

- [x] **Task 2: 修复 temporal_meta.go**（6 处修正）
    - [x] 2.1 goTemporalNthStringLiteralArg — 移除 identifier 接受
    - [x] 2.2 goTemporalNthArgName — 使用 goTemporalNameFromExpr
    - [x] 2.3 applyGoTemporalHandlerMeta — via="temporal.handler", kind 来自 tempHandlerKind
    - [x] 2.4 applyGoTemporalSignalQueryMeta — via="temporal.signal-send"/"temporal.query-call"
    - [x] 2.5 goTemporalCallArgNames — 对齐参考版：string/selector/CapIdent/forwarded-param
    - [x] 2.6 attachGoTemporalCallArgNames — 添加 callee meta

- [x] **Task 3: 创建 temporal_trace.go**（新建 ~15 个辅助函数）
    - [x] 3.1 goEnclosingFuncBody — 定位外层函数体
    - [x] 3.2 goAssignHasTarget — 检查赋值是否有指定目标
    - [x] 3.3 goAssignRHSExpr — 获取赋值右侧匹配表达式
    - [x] 3.4 goIsEnvRead — 检测 os.Getenv/os.LookupEnv 调用
    - [x] 3.5 goIsCmpOr — 检测 cmp.Or 调用
    - [x] 3.6 goStringLiteralValue — 字符串字面量取值
    - [x] 3.7 goArgDefaultValue — 参数默认值解析（literal/const/selector）
    - [x] 3.8 goCallEnvDefaultLiteral — cmp.Or(os.Getenv, "lit") 模式
    - [x] 3.9 goEnvHelperDefaultLiteral — allow-list 助手函数
    - [x] 3.10 goEnvHelperHeuristicDefault — 启发式 env 助手函数
    - [x] 3.11 goIdentIsFileConst — 标识符是否为包级常量
    - [x] 3.12 goTemporalEnvDefaultName — 重写：完整 env-default 链
    - [x] 3.13 goTemporalVarTrace — 重写：完整变量回溯

- [x] **Task 4: 重写 temporal_register.go**（3 个函数对齐参考版）
    - [x] 4.1 goTemporalFuncReturnName — 定位函数声明→解析 return 语句
    - [x] 4.2 goTemporalRegisterStructType — 处理 composite_literal type
    - [x] 4.3 goTemporalRegisterNameOverride — 处理第二个参数的 keyed_element

- [x] **Task 5: 修复 imports.go goWorkflowReceiverAlias**
    - [x] 5.1 处理显式别名（import wf "..."），递归搜索 import_spec 节点

- [x] **Task 6: 测试补齐**
    - [x] 6.1 Temporal 核心函数单元测试（RegisterKind/HandlerKind/SignalQueryOutKind/StartKind/NameFromExpr）
    - [x] 6.2 Temporal dispatch 集成测试（activity literal/selector/identifier child_workflow local_activity）
    - [x] 6.3 Temporal register 集成测试（RegisterActivity/WithOptions/Activities/Workflow/NameOverride）
    - [x] 6.4 Temporal handler 集成测试（SetQueryHandler/GetSignalChannel/SetUpdateHandler + WithOptions）
    - [x] 6.5 Temporal signal/query outbound 测试（SignalWorkflow/SignalExternalWorkflow/QueryWorkflow）
    - [x] 6.6 Temporal start 测试（ExecuteWorkflow/SignalWithStartWorkflow）
    - [x] 6.7 env-default 测试（cmp.Or/if-empty/allow-list/heuristic/const-ref）
    - [x] 6.8 var-trace 测试（literal/const/func-return-name）
    - [x] 6.9 alias 导入测试（import wf "...", wf.ExecuteActivity）
    - [x] 6.10 边界测试（非 dispatch 不误标、非字面量不被检测、闭包 shadow 不匹配）

## 验证方式

```bash
# 每次 task 完成后执行
cd C:/ISEC/Deving/parser
rtk go build ./parser/languages/golang/...
rtk go test ./parser/languages/golang/... -run "TestGoTemporal" -v
```

## 完成检查清单

- [x] 全部 8 个确认 bug 已修复
- [x] 全部 ~10 项功能缺口已补全
- [x] 测试用例数 ≥ 50（当前 59 个：25 单元 + 34 集成）
- [x] 所有文件 ≤ 400 行
- [x] 使用 basetypes 常量代替 magic string
- [x] 公开函数有中文注释
- [x] 通过 `rtk go build ./...`
- [x] 通过 `rtk go test ./parser/languages/golang/...`
