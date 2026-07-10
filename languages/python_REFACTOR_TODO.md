# python 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*PyHandler` 方法。

## edges.go（7 个）

- [ ] `emitPyExtendsEdges` → `(h *PyHandler) emitPyExtendsEdges`
- [ ] `emitPyAnnotationEdges` → `(h *PyHandler) emitPyAnnotationEdges`
- [ ] `emitPyThrowsEdges` → `(h *PyHandler) emitPyThrowsEdges`
- [ ] `resolveCallEdges` → `(h *PyHandler) resolveCallEdges`
- [ ] `resolveDynamicCall` → `(h *PyHandler) resolveDynamicCall`
- [ ] `resolveAttrCall` → `(h *PyHandler) resolveAttrCall`
- [ ] `resolvePlainCall` → `(h *PyHandler) resolvePlainCall`
- [ ] `emitFastAPIDependsEdge` → `(h *PyHandler) emitFastAPIDependsEdge`
- [ ] `stampPyReturnUsage` → `(h *PyHandler) stampPyReturnUsage`

## nodes.go（5 个）

- [ ] `emitFunction` → `(h *PyHandler) emitFunction`
- [ ] `emitMethodNode` → `(h *PyHandler) emitMethodNode`
- [ ] `emitFunctionNode` → `(h *PyHandler) emitFunctionNode`
- [ ] `emitClass` → `(h *PyHandler) emitClass`
- [ ] `emitTopLevelVar` → `(h *PyHandler) emitTopLevelVar`

## imports.go（3 个）

- [ ] `emitImport` → `(h *PyHandler) emitImport`
- [ ] `emitImportFrom` → `(h *PyHandler) emitImportFrom`
- [ ] `emitImportFromRelative` → `(h *PyHandler) emitImportFromRelative`

## function_shape.go（5 个）

- [ ] `emitPyFunctionShape` → `(h *PyHandler) emitPyFunctionShape`
- [ ] `emitPyParamNodes` → `(h *PyHandler) emitPyParamNodes`
- [ ] `emitPyParamTypeEdge` → `(h *PyHandler) emitPyParamTypeEdge`
- [ ] `emitPyReturnEdges` → `(h *PyHandler) emitPyReturnEdges`
- [ ] `emitPyGenericParamNodes` → `(h *PyHandler) emitPyGenericParamNodes`

## dataflow.go（1 个）

- [ ] `emitPyDataflow` → `(h *PyHandler) emitPyDataflow`

## closures.go（2 个）

- [ ] `emitPyClosureNodes` → `(h *PyHandler) emitPyClosureNodes`
- [ ] `emitPyClosureCaptures` → `(h *PyHandler) emitPyClosureCaptures`

## reads.go（6 个）

- [ ] `emitPyFieldAccess` → `(h *PyHandler) emitPyFieldAccess`
- [ ] `emitPythonReads` → `(h *PyHandler) emitPythonReads`
- [ ] `emitPythonWrites` → `(h *PyHandler) emitPythonWrites`
- [ ] `emitPyPropEdge` → `(h *PyHandler) emitPyPropEdge`
- [ ] `resolvePyReceiverType` → `(h *PyHandler) resolvePyReceiverType`
- [ ] `pyCallerReceiverType` → `(h *PyHandler) pyCallerReceiverType`

## celery.go（2 个）

- [ ] `emitPyCeleryTasks` → `(h *PyHandler) emitPyCeleryTasks`
- [ ] `minePyCeleryTasks` → `(h *PyHandler) minePyCeleryTasks`

## django.go（2 个）

- [ ] `emitPyDjangoRoutes` → `(h *PyHandler) emitPyDjangoRoutes`
- [ ] `minePyDjangoRoutes` → `(h *PyHandler) minePyDjangoRoutes`

## fastapi.go（2 个）

- [ ] `emitPyFastAPIRoutes` → `(h *PyHandler) emitPyFastAPIRoutes`
- [ ] `minePyFastAPIRoutes` → `(h *PyHandler) minePyFastAPIRoutes`

## flask.go（2 个）

- [ ] `emitPyFlaskRoutes` → `(h *PyHandler) emitPyFlaskRoutes`
- [ ] `minePyFlaskRoutes` → `(h *PyHandler) minePyFlaskRoutes`

## pubsub.go（1 个）

- [ ] `detectPyPubsubCall` → `(h *PyHandler) detectPyPubsubCall`（操作 result）

## helpers.go（1 个）

- [ ] `detectPythonORMModel` → `(h *PyHandler) detectPythonORMModel`

---

总计：~48 个函数
