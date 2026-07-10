# 语言提取器 Handler 方法编码规范

## 一、核心原则

所有操作用户数据（`*NodeEmitter`、`*ExtractionResult`、`*Edge`）的**发射函数（emit）**、**边元数据填充函数（apply/stamp）**、**结果改写函数（rewire/resolve）** 必须实现为对应 Handler 结构体的**方法**，而非独立包级函数。

### 正确模式 ✅

```go
// handler 方法，可访问 GoHandler 全部字段上下文
func (h *GoHandler) emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, result *basetypes.ExtractionResult) {
    for _, r := range typeRefs {
        callerID := langutils.FindEnclosingFunc(funcRanges, r.line)
        h.emitTypeRefEdge(callerID, r.typeName, r.pkg, filePath, r.line, r.kind, result)
    }
}
```

### 错误模式 ❌

```go
// 独立包级函数 — 无法访问 handler 字段，上下文信息不完整
func emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, result *basetypes.ExtractionResult) {
    for _, r := range typeRefs { ... }
}
```

## 二、适用范围

以下签名模式的函数**必须**转为 Handler 方法：

| 参数中含有 | 说明 | 必须转方法 |
|:----------|------|:----------:|
| `*basetypes.NodeEmitter` | 节点/边发射器 | ✅ 必须 |
| `*basetypes.ExtractionResult` | 提取结果，含 Nodes/Edges | ✅ 必须 |
| `*basetypes.Edge` 并修改其 Meta | 边元数据填充 | ✅ 必须 |
| `*basetypes.Node` 并修改其 Meta | 节点元数据填充 | ✅ 必须 |

以下模式**不需要**转为 Handler 方法：

| 模式 | 说明 |
|:----|------|
| `detect*` 纯函数返回 `(result, ok)` | 仅检测，不操作 emitter/result |
| `normalize*` 纯字符串变换 | 无副作用 |
| `extract*` 返回 `[]string` 等纯数据 | 解析辅助 |
| 纯工具函数（如 `splitBracketAware`） | 无状态计算 |

## 三、反例类型清单（所有语言通用）

### 3.1 独立 emit 函数（取 `*NodeEmitter` / `*ExtractionResult`）

每个语言提取器中，以下模式是反例：

```go
// ❌ golang 反例 — 见 type_edges.go
func emitTypeRefEdge(callerID, typeName, pkg, filePath string, line int, kind basetypes.EdgeKind, result *basetypes.ExtractionResult) {
    result.AddEdge(...)  // ← 操作 result，应该是 h.emitTypeRefEdge(...)
}

// ❌ python 反例 — 见 nodes.go
func emitFunction(funcNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, annotationSeen map[string]bool) string {
    em.Result.AddNode(...)  // ← 操作 emitter，应该是 h.emitFunction(...)
}

// ❌ typescript 反例 — 见 edges.go
func emitTSClassHeritage(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult) {
    result.AddEdge(...)  // ← 操作 result，应该是 h.emitTSClassHeritage(...)
}
```

### 3.2 独立 apply/stamp 函数（取 `*Edge` 并改写 Meta）

```go
// ❌ golang 反例 — grpc.go
func applyGoGRPCRegisterMeta(edge *basetypes.Edge, c goDeferredCall, src []byte, tenv typeEnv) {
    edge.Meta[...] = ...  // ← 改写 edge，应该是 h.applyGoGRPCRegisterMeta(...)
}

// ❌ temporal.go
func applyGoTemporalDispatchMeta(edge *basetypes.Edge, c goDeferredCall) {
    edge.Meta[...] = ...  // ← 改写 edge，应该是 h.applyGoTemporalDispatchMeta(...)
}
```

### 3.3 独立 scan/rewire/mine 函数（取 `*ExtractionResult` 或修改 Node）

```go
// ❌ golang 反例 — edges.go
func scanGoPragmas(src []byte, line int, node *basetypes.Node) {
    node.Meta["pragmas"] = ...  // ← 改写 node，应该是 h.scanGoPragmas(...)
}

// ❌ golang 反例 — edges.go
func resolveConstAliasChain(result *basetypes.ExtractionResult) {
    // ← 遍历改写 result 内部数据
}
```

## 四、各语言现存反例清单

### 4.1 golang（37 个非测试文件，~55 个反例）

| 文件 | 函数 | 违规签名 |
|:-----|------|----------|
| `handler.go` | `emitGoInstantiates` | `(instantiates, funcRanges, filePath, result)` |
| `handler.go` | `emitGoTypeRefs` | `(typeRefs, funcRanges, filePath, result)` |
| `handler.go` | `emitGoValueSels` | `(valueSels, funcRanges, tenv, paramsByFunc, filePath, result)` |
| `handler.go` | `emitGoValueIdents` | `(valueIdents, funcRanges, filePath, result)` |
| `handler.go` | `emitGoWrites` | `(writes, funcRanges, tenv, paramsByFunc, filePath, result)` |
| `handler.go` | `emitGoFuncDataflows` | `(result, root, src, paramNamesByFunc, imports, em)` |
| `edges.go` | `emitGoThrowsEdges` | `(node, resultCap, filePath, result)` |
| `edges.go` | `scanGoPragmas` | `(src, line, node)` |
| `edges.go` | `resolveConstAliasChain` | `(result)` |
| `edges.go` | `recordGoGRPCStubVar` | `(m, src, grpcStubVars)` |
| `type_edges.go` | `emitTypeRefEdge` | `(callerID, typeName, pkg, filePath, line, kind, result)` |
| `type_edges.go` | `emitInstantiatesEdge` | `(callerID, typeName, pkg, filePath, line, result)` |
| `type_edges.go` | `emitValueRefEdge` | `(callerID, fieldName, filePath, line, kind, meta, tenv, result)` |
| `type_edges.go` | `resolveTypeToNode` | `(typeName, pkg, filePath, result)` |
| `call_edges.go` | `emitGoCallEdge` | `(c, callerID, imports, tenv, em)` |
| `call_edges.go` | `emitGoCallEdgeWithTempAdvanced` | `(c, callerID, imports, tenv, paramsByFunc, ..., em)` |
| `call_edges.go` | `emitGoCallEdgeWithTemp` | `(c, callerID, imports, tenv, em)` |
| `call_edges.go` | `stampGoReturnUsage` | `(edge, c, callerID, src, paramNamesByFunc)` |
| `call_edges.go` | `resolveSpawnTarget` | `(c, result)` |
| `channels.go` | `emitGoChannelEdges` | `(ownerID, stmt, src, filePath, result)` |
| `channels.go` | `emitGoChannelSend` | `(ownerID, n, src, filePath, result)` |
| `channels.go` | `emitGoChannelRecv` | `(ownerID, n, src, filePath, result)` |
| `dataflow.go` | `emitGoDataflow` | `(ownerID, ownerStartLine, body, paramsByName, imports, ..., em)` |
| `closures.go` | `emitGoClosureNodes` | `(ownerID, ownerStartLine, body, src, em, imports)` |
| `closures.go` | `emitGoClosureCaptures` | `(closureID, funcLit, src, em, imports)` |
| `function_shape.go` | `emitGoFunctionShape` | `(ownerID, declNode, paramsCap, resultCap, src, em, line, imports)` |
| `function_shape.go` | `emitGoParamNodes` | `(ownerID, paramList, src, em, line)` |
| `function_shape.go` | `emitSingleParam` | `(ownerID, decl, src, em, line, pos)` |
| `function_shape.go` | `emitParamTypeEdge` | `(paramID, typeNode, src, em, line)` |
| `function_shape.go` | `emitParamSimpleType` | `(paramID, typeNode, src, em, line)` |
| `function_shape.go` | `emitTypedAsConcept` | `(paramID, concept, typeNode, src, em, line)` |
| `function_shape.go` | `emitTypedAsConceptPtr` | `(paramID, concept, typeNode, src, em, line)` |
| `function_shape.go` | `emitTypedAsConceptMulti` | `(paramID, concept, typeNode, src, em, line)` |
| `function_shape.go` | `emitGoCompositeType` | `(parentNode, typeNode, src, em, line)` |
| `function_shape.go` | `emitGoReturnEdges` | `(ownerID, resultCap, src, em, line)` |
| `generic_params.go` | `emitGoGenericParamNodes` | `(ownerID, declNode, src, em, line)` |
| `struct_fields.go` | `emitGoStructFields` | `(structNode, src, ownerID, ownerName, fileID, em)` |
| `struct_fields.go` | `emitGoFieldNode` | `(decl, anchor, fieldName, fieldType, ownerID, ownerName, fileID, src, em)` |
| `orm.go` | `detectGoORMModel` | `(structNode, src, ownerID, ownerName, em)` — 虽叫 detect 但操作 em |
| `orm_helpers.go` | `rewireORMTableNameOverrides` | `(root, src, result)` |
| `temporal.go` | `markGoTemporalWrapper` | `(em, callerID, kind, param)` |
| `temporal.go` | `applyGoTemporalRegisterMeta` | `(edge, c)` |
| `temporal.go` | `applyGoTemporalDispatchMeta` | `(edge, c)` |
| `temporal_meta.go` | `applyGoTemporalHandlerMeta` | `(edge, c)` |
| `temporal_meta.go` | `applyGoTemporalSignalQueryMeta` | `(edge, c)` |
| `temporal_meta.go` | `applyGoTemporalStartMeta` | `(edge, c)` |
| `grpc.go` | `applyGoGRPCRegisterMeta` | `(edge, c, src, tenv)` |
| `gin.go` | `emitGoGinRoutes` | `(events, callerLookup, em)` |
| `gin.go` | `mineGinMiddleware` | `(src, em)` |
| `sql.go` | `emitGoSQLEvents` | `(events, dialect, callerLookup, em)` |
| `sql.go` | `emitGoSQLCallsiteEdges` | `(src, callerLookup, em)` |
| `strings.go` | `emitGoStringEvents` | `(events, callerLookup, em)` |
| `flags.go` | `emitGoFlagChecks` | `(events, callerLookup, em)` |
| `configs.go` | `emitGoConfigKeys` | `(events, callerLookup, em)` |
| `pubsub.go` | `emitGoPubsubEvents` | `(events, callerLookup, em)` |
| `observability.go` | `emitGoObservabilityEvents` | `(events, callerLookup, em)` |
| `websocket.go` | `emitGoWebSocketEvents` | `(events, callerLookup, em)` |
| `websocket.go` | `emitGoWebSocketEdges` | `(src, em)` |

### 4.2 python（~40+ 反例）

| 文件 | 函数 | 违规原因 |
|:-----|:-----|:---------|
| `nodes.go` | `emitFunction` | 参数含 `em *NodeEmitter` |
| `nodes.go` | `emitMethodNode` | 同上 |
| `nodes.go` | `emitFunctionNode` | 同上 |
| `nodes.go` | `emitClass` | 同上 |
| `nodes.go` | `emitTopLevelVar` | 同上 |
| `edges.go` | `resolveCallEdges` | 参数含 `result *ExtractionResult` |
| `edges.go` | `emitPyExtendsEdges` | 同上 |
| `edges.go` | `emitPyAnnotationEdges` | 同上 |
| `edges.go` | `emitPyThrowsEdges` | 同上 |
| `function_shape.go` | `emitPyFunctionShape` | 参数含 `result *ExtractionResult` |
| `function_shape.go` | `emitPyParamNodes` | 同上 |
| `function_shape.go` | `emitPyReturnEdges` | 同上 |
| `function_shape.go` | `emitPyGenericParamNodes` | 同上 |
| `imports.go` | `emitImport` | 参数含 `em *NodeEmitter` |
| `imports.go` | `emitImportFrom` | 同上 |
| `imports.go` | `emitImportFromRelative` | 同上 |
| `dataflow.go` | `emitPyDataflow` | 参数含 `em *NodeEmitter` |
| `closures.go` | `emitPyClosureNodes` | 参数含 `result *ExtractionResult` |
| `closures.go` | `emitPyClosureCaptures` | 同上 |
| `reads.go` | `emitPyFieldAccess` | 参数含 `em *NodeEmitter` |
| `reads.go` | `emitPythonReads` | 同上 |
| `reads.go` | `emitPythonWrites` | 同上 |
| `celery.go` | `emitPyCeleryTasks` | 同上 |
| `celery.go` | `minePyCeleryTasks` | 同上 |
| `django.go` | `emitPyDjangoRoutes` | 同上 |
| `django.go` | `minePyDjangoRoutes` | 同上 |
| `fastapi.go` | `emitPyFastAPIRoutes` | 同上 |
| `fastapi.go` | `minePyFastAPIRoutes` | 同上 |
| `flask.go` | `emitPyFlaskRoutes` | 同上 |
| `flask.go` | `minePyFlaskRoutes` | 同上 |
| `pubsub.go` | `detectPyPubsubCall` | 参数含 `result *ExtractionResult` |
| `helpers.go` | `detectPythonORMModel` | 同上 |

> 注：`*PyHandler` 方法已分布在 `handler.go`、`calls_processor.go`、`routes_processor.go`、`sql_processor.go`。反例集中在 `nodes.go`/`edges.go`/`function_shape.go`/`reads.go` 等文件中。

### 4.3 typescript（~50+ 反例）

| 文件 | 函数 | 违规原因 |
|:-----|:-----|:---------|
| `edges.go` | `emitTSClassHeritage` | 参数含 `result *ExtractionResult` |
| `edges.go` | `emitTSInterfaceHeritage` | 同上 |
| `edges.go` | `emitTSHeritageClause` | 同上 |
| `edges.go` | `emitTSClauseTargets` | 同上 |
| `edges.go` | `emitTSMethodAnnotationEdges` | 参数含 `em *NodeEmitter` |
| `edges.go` | `emitTSAnnotationEdges` | 同上 |
| `function_shape.go` | `emitTSFunctionShapeSubGraph` | 参数含 `result *ExtractionResult` |
| `function_shape.go` | `emitTSFunctionShape` | 同上 |
| `function_shape.go` | `emitTSParamNodes` | 同上 |
| `function_shape.go` | `emitTSReturnEdges` | 同上 |
| `function_shape.go` | `emitTSGenericParamNodes` | 同上 |
| `nestjs.go` | `walkClassMembers` | 参数含 `em *NodeEmitter` |
| `nestjs.go` | `dispatchConstructorMembers` | 参数含 `result *ExtractionResult` |
| `nestjs.go` | `emitInjectFromDecorator` | 同上 |
| `nestjs.go` | `emitProvidersFromObject` | 同上 |
| `nestjs.go` | `emitDispatchFromDecorator` | 同上 |
| `jsx.go` | `emitJSXRenderEdges` | 参数含 `em *NodeEmitter` |
| `orm.go` | `detectTypeScriptORMModel` | 参数含 `result *ExtractionResult` |
| `dataflow.go` | `emitTSDataflow` | 参数含 `em *NodeEmitter` |
| `closures.go` | `emitTSClosureNodes` | 同上 |
| `closures.go` | `emitTSClosureCaptures` | 参数含 `result *ExtractionResult` |

### 4.4 javascript（~30+ 反例）

| 文件 | 函数 | 违规原因 |
|:-----|:-----|:---------|
| `dataflow.go` | `emitJSDataflow` | 参数含 `result *ExtractionResult` |
| `closures.go` | `emitJSClosureNodes` | 同上 |
| `jsx.go` | `emitJSXRenderEdges` | 同上 |
| `fields.go` | `walkClassBodyForFields` | 同上 |
| `fields.go` | `emitFieldDefinition` | 同上 |
| `function_shape.go` | `emitJSFunctionShapeSubGraph` | 同上 |
| `function_shape.go` | `emitJSFunctionShape` | 同上 |
| `express.go` | `emitJSExpressRoutes` | 参数含 `em *NodeEmitter` |
| `express.go` | `mineJSExpressRoutes` | 同上 |
| `hono.go` | `emitJSHonoRoutes` | 同上 |
| `hono.go` | `mineJSHonoRoutes` | 同上 |
| `nextjs.go` | `emitJSNextJSRoutes` | 同上 |
| `nextjs.go` | `mineJSNextJSRoutes` | 同上 |
| `reads.go` | `jsEmitFieldReads` | 参数含 `result *ExtractionResult` |
| `reads.go` | `jsEmitFieldWrites` | 同上 |
| `imports.go` | `emitImport`（JSHandler 方法） | ✅ 已正确 |
| `imports.go` | `emitDynamicImport`（JSHandler 方法） | ✅ 已正确 |
| `imports.go` | `emitRequire`（JSHandler 方法） | ✅ 已正确 |

### 4.5 java（~30+ 反例）

| 文件 | 函数 | 违规原因 |
|:-----|:-----|:---------|
| `dataflow.go` | `emitJavaDataflow` | 参数含 `result *ExtractionResult` |
| `closures.go` | `emitJavaClosureNodes` | 同上 |
| `edges.go` | `emitJavaAnnotationEdges` | 同上 |
| `edges.go` | `emitJavaThrowsEdges` | 同上 |
| `fields.go` | `emitJavaFieldEdges` | 同上 |
| `function_shape.go` | `emitJavaFunctionShape` | 同上 |
| `function_shape.go` | `emitJavaParamNodes` | 同上 |
| `function_shape.go` | `emitJavaReturnEdges` | 同上 |
| `function_shape.go` | `emitJavaGenericParamNodes` | 同上 |
| `orm.go` | `emitJavaORMEdges` | 同上 |
| `spring_config.go` | `mineSpringConfigReads` | 同上 |
| `reads.go` | `emitJavaReads` | 同上 |
| `reads.go` | `emitJavaWrites` | 同上 |
| `reads.go` | `emitJavaReadWriteEdge` | 同上 |

### 4.x 注意事项

**纯 `detect*` 函数**（不操作 emitter/result，仅返回检测结果）不作为反例：

```go
// ✅ 正确的 detect 风格 — 纯函数返回 tuple，不涉及 emitter
func detectGoSQLCall(callExpr *sitter.Node, method string, src []byte) ([]sql.TableRef, []sql.ColumnRef, string, bool)
func detectGoGinRoute(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool)
func detectGoFlagCheck(callExpr *sitter.Node, method string, src []byte) (provider, name string, ok bool)
```

这些函数已被 P0 阶段的 `emitGoSelectorCall` 调用，返回值由 caller 写入 `goQueryState`，不需要转为方法。但如果某个 `detect` 函数内部直接操作了 `result.AddNode/AddEdge`，则必须转为方法。

## 五、转为 Handler 方法的好处

1. **访问 handler 状态字段**：如 `GoHandler.envHelperExtra`、`GoHandler.qAll` 等配置
2. **统一调用约定**：所有 emit/apply 函数通过 `h.emitXxx(...)` 调用，风格一致
3. **便于未来扩展**：新增 handler 状态时不影响独立函数签名
4. **便于单元测试**：可通过 mock handler 替换方法行为

## 六、重构指导原则

1. **仅修改函数签名**：在函数名前加 `(h *XxxHandler)` receiver，调用方不变（同包内）
2. **保持参数列表精简**：已有 handler 上下文的不再需要重复参数
3. **不改变逻辑**：纯签名转换，不改函数体
4. **按文件分批重构**：从 handler.go → type_edges.go → call_edges.go → function_shape.go → 框架文件

### 转换示例

```go
// 转换前（edges.go）
func scanGoPragmas(src []byte, line int, node *basetypes.Node) {
    node.Meta["pragmas"] = extractPragmas(src, line)
}

// 转换后（edges.go，同一文件）
func (h *GoHandler) scanGoPragmas(src []byte, line int, node *basetypes.Node) {
    node.Meta["pragmas"] = extractPragmas(src, line)
}
```

```go
// 转换前（sql.go）
func emitGoSQLEvents(events []goSQLEvent, dialect string, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
    for _, e := range events { em.Result.AddNode(...); em.Result.AddEdge(...) }
}

// 转换后（sql.go，同一文件）
func (h *GoHandler) emitGoSQLEvents(events []goSQLEvent, dialect string, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
    for _, e := range events { em.Result.AddNode(...); em.Result.AddEdge(...) }
}
```

```python
# 转换前（python/nodes.py）
def emitFunction(funcNode, src, em, annotationSeen):
    ...

# 转换后（python/nodes.py）
def (h *PyHandler) emitFunction(funcNode, src, em, annotationSeen):
    ...
```

## 七、检查清单

新增或修改代码时，逐条检查：

- [ ] 函数是否接收 `*NodeEmitter` 或 `*ExtractionResult`？→ 是 → 必须为 Handler 方法
- [ ] 函数是否接收 `*Edge` 并改写其 `Meta`？→ 是 → 必须为 Handler 方法
- [ ] 函数是否接收 `*Node` 并改写其 `Meta`？→ 是 → 必须为 Handler 方法
- [ ] 函数是否仅返回检测结果（`detect*` 风格）？→ 是 → 可保持独立
- [ ] 函数是否为纯字符串计算/类型变换？→ 是 → 可保持独立
