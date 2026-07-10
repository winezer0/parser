# kotlin 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*KtHandler` 方法。

## closures.go（3 个）

- [ ] `emitKotlinLambdaCaptures` → `(h *KtHandler) emitKotlinLambdaCaptures`
- [ ] `emitKotlinClosureNodes` → `(h *KtHandler) emitKotlinClosureNodes`
- [ ] `emitKotlinClosureCaptures` → `(h *KtHandler) emitKotlinClosureCaptures`

## dataflow.go（4 个）

- [ ] `emitKotlinDataflow` → `(h *KtHandler) emitKotlinDataflow`
- [ ] `findKotlinOwnerReceiver` → `(h *KtHandler) findKotlinOwnerReceiver`
- [ ] `buildKotlinFieldIndex` → `(h *KtHandler) buildKotlinFieldIndex`

## function_shape.go（2 个）

- [ ] `emitKotlinFunctionShapeSubGraph` → `(h *KtHandler) emitKotlinFunctionShapeSubGraph`
- [ ] `emitKotlinFunctionShape` → `(h *KtHandler) emitKotlinFunctionShape`

## ktor.go（3 个）

- [ ] `emitKtorEdges` → `(h *KtHandler) emitKtorEdges`
- [ ] `emitKtorRouteCall` → `(h *KtHandler) emitKtorRouteCall`

## spring.go（6 个）

- [ ] `emitSpringEdges` → `(h *KtHandler) emitSpringEdges`
- [ ] `emitSpringBeanMeta` → `(h *KtHandler) emitSpringBeanMeta`
- [ ] `emitSpringRouteEdge` → `(h *KtHandler) emitSpringRouteEdge`
- [ ] `emitSpringInjectEdge` → `(h *KtHandler) emitSpringInjectEdge`
- [ ] `emitSpringEntityMeta` → `(h *KtHandler) emitSpringEntityMeta`

## imports.go（1 个）

- [ ] `emitImport` → `(h *KtHandler) emitImport`（已在 imports.go 中作为方法实现，确认 ✅）

---

总计：~17 个函数
