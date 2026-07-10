# csharp 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*CSharpHandler` 方法。

## aspnet.go（4 个）

- [ ] `emitAspNetEdges` → `(h *CSharpHandler) emitAspNetEdges`
- [ ] `emitAspNetControllerAttr` → `(h *CSharpHandler) emitAspNetControllerAttr`
- [ ] `emitAspNetActionAttr` → `(h *CSharpHandler) emitAspNetActionAttr`

## closures.go（1 个）

- [ ] `emitCSharpClosureNodes` → `(h *CSharpHandler) emitCSharpClosureNodes`

## dataflow.go（1 个）

- [ ] `emitCSDataflow` → `(h *CSharpHandler) emitCSDataflow`

## efcore.go（5 个）

- [ ] `emitEFCoreEdges` → `(h *CSharpHandler) emitEFCoreEdges`
- [ ] `markDbContext` → `(h *CSharpHandler) markDbContext`
- [ ] `emitDbSetProperties` → `(h *CSharpHandler) emitDbSetProperties`
- [ ] `markEntityModel` → `(h *CSharpHandler) markEntityModel`

## events.go（2 个）

- [ ] `emitCSharpEvents` → `(h *CSharpHandler) emitCSharpEvents`
- [ ] `emitCSharpIndexers` → `(h *CSharpHandler) emitCSharpIndexers`
- [ ] `findContainerIDAtLine` → `(h *CSharpHandler) findContainerIDAtLine`

## function_shape.go（2 个）

- [ ] `stampCSharpFunctionShape` → `(h *CSharpHandler) stampCSharpFunctionShape`
- [ ] `emitCSFunctionShapeSubGraph` → `(h *CSharpHandler) emitCSFunctionShapeSubGraph`

## nodes.go（1 个）

- [ ] `csAddMemberNode` → `(h *CSharpHandler) csAddMemberNode`

## reads.go（5 个）

- [ ] `buildCSharpFieldInfoIndex` → `(h *CSharpHandler) buildCSharpFieldInfoIndex`
- [ ] `emitCSharpReads` → `(h *CSharpHandler) emitCSharpReads`
- [ ] `resolveCSharpValueTypeFromNode` → `(h *CSharpHandler) resolveCSharpValueTypeFromNode`
- [ ] `inferCSharpMemberAccessType` → `(h *CSharpHandler) inferCSharpMemberAccessType`

## writes.go（1 个）

- [ ] `emitCSharpWrites` → `(h *CSharpHandler) emitCSharpWrites`

## helpers.go（5 个）

- [ ] `buildCSharpMethodIndex` → `(h *CSharpHandler) buildCSharpMethodIndex`
- [ ] `buildCSharpMethodInfoIndex` → `(h *CSharpHandler) buildCSharpMethodInfoIndex`
- [ ] `findCSharpMethodNodeID` → `(h *CSharpHandler) findCSharpMethodNodeID`
- [ ] `resolveCSharpReceiverType` → `(h *CSharpHandler) resolveCSharpReceiverType`
- [ ] `csharpCallerReceiverType` → `(h *CSharpHandler) csharpCallerReceiverType`
- [ ] `inferCSharpInvocationReturnType` → `(h *CSharpHandler) inferCSharpInvocationReturnType`
- [ ] `inferCSharpLocalType` → `(h *CSharpHandler) inferCSharpLocalType`

---

总计：~30 个函数
