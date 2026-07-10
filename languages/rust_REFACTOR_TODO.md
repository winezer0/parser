# rust 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*RustHandler` 方法。

## edges.go（8 个）

- [ ] `emitRustDeferredCalls` → `(h *RustHandler) emitRustDeferredCalls`
- [ ] `buildRustPathCallTarget` → `(h *RustHandler) buildRustPathCallTarget`
- [ ] `emitRustDeferredReads` → `(h *RustHandler) emitRustDeferredReads`
- [ ] `emitRustDeferredWrites` → `(h *RustHandler) emitRustDeferredWrites`
- [ ] `emitRustDeferredIndexReads` → `(h *RustHandler) emitRustDeferredIndexReads`
- [ ] `emitRustDeferredIndexWrites` → `(h *RustHandler) emitRustDeferredIndexWrites`
- [ ] `resolveRustRecvType` → `(h *RustHandler) resolveRustRecvType`
- [ ] `findRustFieldNodeID` → `(h *RustHandler) findRustFieldNodeID`

## events.go（3 个）

- [ ] `emitRustTracingEvents` → `(h *RustHandler) emitRustTracingEvents`
- [ ] `emitRustChannelEvents` → `(h *RustHandler) emitRustChannelEvents`
- [ ] `findNodeByID` → `(h *RustHandler) findNodeByID`

## dataflow.go（2 个）

- [ ] `emitRsDataflow` → `(h *RustHandler) emitRsDataflow`
- [ ] `rsCallerReceiverLookup` → `(h *RustHandler) rsCallerReceiverLookup`

## closures.go（1 个）

- [ ] `emitRustClosureNodes` → `(h *RustHandler) emitRustClosureNodes`

## function_shape.go（2 个）

- [ ] `emitRustFunctionShapeSubGraph` → `(h *RustHandler) emitRustFunctionShapeSubGraph`
- [ ] `stampRustFunctionShape` → `(h *RustHandler) stampRustFunctionShape`

## actix.go（3 个）

- [ ] `emitActixEdges` → `(h *RustHandler) emitActixEdges`
- [ ] `emitActixRouteAttr` → `(h *RustHandler) emitActixRouteAttr`
- [ ] `emitActixServerRun` → `(h *RustHandler) emitActixServerRun`

## axum.go（2 个）

- [ ] `emitAxumEdges` → `(h *RustHandler) emitAxumEdges`
- [ ] `emitAxumRouteEdge` → `(h *RustHandler) emitAxumRouteEdge`

## helpers.go（3 个）

- [ ] `buildRustFuncRanges` → `(h *RustHandler) buildRustFuncRanges`
- [ ] `findEnclosingRustFunc` → `(h *RustHandler) findEnclosingRustFunc`
- [ ] `buildRustMethodIndex` → `(h *RustHandler) buildRustMethodIndex`

---

总计：~24 个函数
