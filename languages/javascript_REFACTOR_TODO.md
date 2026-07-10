# javascript 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*JSHandler` 方法。

## dataflow.go（3 个）

- [ ] `emitJSDataflow` → `(h *JSHandler) emitJSDataflow`
- [ ] `buildJSFieldInfoIndex` → `(h *JSHandler) buildJSFieldInfoIndex`
- [ ] `findJSOwnerReceiver` → `(h *JSHandler) findJSOwnerReceiver`

## closures.go（1 个）

- [ ] `emitJSClosureNodes` → `(h *JSHandler) emitJSClosureNodes`

## jsx.go（2 个）

- [ ] `emitJSXRenderEdges` → `(h *JSHandler) emitJSXRenderEdges`
- [ ] `findJSFuncBody` → `(h *JSHandler) findJSFuncBody`

## fields.go（2 个）

- [ ] `walkClassBodyForFields` → `(h *JSHandler) walkClassBodyForFields`
- [ ] `emitFieldDefinition` → `(h *JSHandler) emitFieldDefinition`

## function_shape.go（2 个）

- [ ] `emitJSFunctionShapeSubGraph` → `(h *JSHandler) emitJSFunctionShapeSubGraph`
- [ ] `emitJSFunctionShape` → `(h *JSHandler) emitJSFunctionShape`

## express.go（2 个）

- [ ] `emitJSExpressRoutes` → `(h *JSHandler) emitJSExpressRoutes`
- [ ] `mineJSExpressRoutes` → `(h *JSHandler) mineJSExpressRoutes`

## hono.go（2 个）

- [ ] `emitJSHonoRoutes` → `(h *JSHandler) emitJSHonoRoutes`
- [ ] `mineJSHonoRoutes` → `(h *JSHandler) mineJSHonoRoutes`

## nextjs.go（2 个）

- [ ] `emitJSNextJSRoutes` → `(h *JSHandler) emitJSNextJSRoutes`
- [ ] `mineJSNextJSRoutes` → `(h *JSHandler) mineJSNextJSRoutes`

## reads.go（2 个）

- [ ] `jsEmitFieldReads` → `(h *JSHandler) jsEmitFieldReads`
- [ ] `jsEmitFieldWrites` → `(h *JSHandler) jsEmitFieldWrites`

---

总计：~19 个函数
